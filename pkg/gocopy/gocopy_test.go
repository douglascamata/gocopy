package gocopy

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

type testDataFetcher struct {
	filename string
}

func (f testDataFetcher) Fetch() ([]byte, error) {
	file, err := os.ReadFile(filepath.Join("testdata", f.filename))
	return file, err
}

func mustReadTestData(filename string) []byte {
	file, err := os.ReadFile(filepath.Join("testdata", filename))
	if err != nil {
		panic(err)
	}
	return bytes.TrimSpace(file)
}

func TestCopyFunction(t *testing.T) {
	type args struct {
		fetcher sourceFetcher
		fnName  string
	}
	tests := []struct {
		name         string
		args         args
		wantErr      error
		wantFunction []byte
	}{
		{
			name: "Copy existing function",
			args: args{
				fetcher: testDataFetcher{filename: "decode.go.test"},
				fnName:  "Unmarshal",
			},
			wantErr:      nil,
			wantFunction: mustReadTestData("decode_unmarshal.go.test"),
		},
		{
			name: "Copy non-existing function",
			args: args{
				fetcher: testDataFetcher{filename: "decode.go.test"},
				fnName:  "Foobar",
			},
			wantErr: ErrFunctionNotFound{functionName: "Foobar"},
		},
		{
			name: "Copy from invalid syntax file",
			args: args{
				fetcher: testDataFetcher{filename: "bad_decode.go.test"},
				fnName:  "Foobar",
			},
			wantErr: ErrInvalidGoSource{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := CopyFunction(tt.args.fetcher, tt.args.fnName)
			if tt.wantErr != nil {
				assert.ErrorContains(t, err, tt.wantErr.Error())
				return
			}
			assert.NoError(t, err)
			assert.EqualValues(t, string(tt.wantFunction), out)
		})
	}
}

func TestCopyTypeFunction(t *testing.T) {
	type args struct {
		fetcher        sourceFetcher
		typeName       string
		includeMethods bool
	}
	tests := []struct {
		name     string
		args     args
		wantErr  error
		wantType []byte
	}{
		{
			name: "Copy existing type",
			args: args{
				fetcher:        testDataFetcher{filename: "decode.go.test"},
				typeName:       "Number",
				includeMethods: true,
			},
			wantErr:  nil,
			wantType: mustReadTestData("decode_number.go.test"),
		},
		{
			name: "Copy non-existing type",
			args: args{
				fetcher:        testDataFetcher{filename: "decode.go.test"},
				typeName:       "Foobar",
				includeMethods: true,
			},
			wantErr: ErrTypeNotFound{typeName: "Foobar"},
		},
		{
			name: "Copy from invalid syntax file",
			args: args{
				fetcher:        testDataFetcher{filename: "bad_decode.go.test"},
				typeName:       "Foobar",
				includeMethods: true,
			},
			wantErr: ErrInvalidGoSource{},
		},
		{
			name: "Parses grouped types correctly",
			args: args{
				fetcher:        testDataFetcher{filename: "grouped_types.go.test"},
				typeName:       "A",
				includeMethods: true,
			},
			wantType: mustReadTestData("grouped_types_a.go.test"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := CopyType(tt.args.fetcher, tt.args.typeName, tt.args.includeMethods)
			if tt.wantErr != nil {
				assert.ErrorContains(t, err, tt.wantErr.Error())
				return
			}
			assert.NoError(t, err)
			assert.EqualValues(t, string(tt.wantType), strings.TrimSpace(out))
		})
	}
}

type testFetcher struct {
	source string
}

func (f testFetcher) Fetch() ([]byte, error) {
	return []byte(f.source), nil
}

func TestCopyVariable(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		varName  string
		want     string
		wantErr  bool
		errType  error
	}{
		{
			name: "copy simple variable",
			source: `package main
var testVar = "hello"`,
			varName: "testVar",
			want:    `var testVar = "hello"`,
			wantErr: false,
		},
		{
			name: "copy const",
			source: `package main
const constVar = 42`,
			varName: "constVar",
			want:    "const constVar = 42",
			wantErr: false,
		},
		{
			name: "copy variable with doc",
			source: `package main
// DocString explains the variable
var docVar = true`,
			varName: "docVar",
			want: `// DocString explains the variable
var docVar = true`,
			wantErr: false,
		},
		{
			name: "variable not found",
			source: `package main
var existingVar = 1`,
			varName: "nonexistentVar",
			wantErr: true,
			errType: ErrVariableNotFound{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fetcher := testFetcher{source: tt.source}
			got, err := CopyVariable(fetcher, tt.varName)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got none")
					return
				}
				if _, ok := err.(error); !ok {
					t.Errorf("expected error of type %T but got %T", tt.errType, err)
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if strings.TrimSpace(got) != tt.want {
				t.Errorf("CopyVariable() = %v, want %v", got, tt.want)
			}
		})
	}
}
