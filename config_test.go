package config_test

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/andreiavrammsd/config"
	"github.com/andreiavrammsd/config/testdata"
)

const testdataFile string = "testdata/.env"

func TestFromFileWithDefaultFile(t *testing.T) {
	// Temporarily switch to testdata directory to read .env by default
	cwd, _ := os.Getwd() //nolint:errcheck
	os.Chdir("testdata") //nolint:errcheck

	defer func() {
		os.Chdir(cwd) //nolint:errcheck
	}()

	expected := testdata.GetExpectedOutput()

	actual := testdata.Config{}
	if err := config.New().FromFile(&actual); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("\nhave: %v\nwant: %v", actual, expected)
	}
}

func TestFromFileWithCustomFiles(t *testing.T) {
	expected := testdata.EnvFile{
		AAA:    "BBB",
		Config: testdata.GetExpectedOutput(),
	}

	actual := testdata.EnvFile{}
	if err := config.New().FromFile(&actual, "testdata/.env", "testdata/.env2"); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("\nhave: %v\nwant: %v", actual, expected)
	}
}

func TestFromFileWithOneMissingFile(t *testing.T) {
	actual := testdata.EnvFile{}
	err := config.New().FromFile(&actual, "somefile")

	if err == nil {
		t.Fatal("error expected")
	}

	if err.Error() != "open somefile: no such file or directory" {
		t.Fatal("incorrect error message:", err)
	}
}

func TestFromFileWithMultipleFilesWhenOneIsMissing(t *testing.T) {
	actual := testdata.EnvFile{}
	err := config.New().FromFile(&actual, "testdata/.env", "someotherfile", "testdata/.env2")

	if err == nil {
		t.Fatal("error expected")
	}

	if err.Error() != "open someotherfile: no such file or directory" {
		t.Fatal("incorrect error message:", err)
	}
}

func TestFromReader(t *testing.T) {
	var cfg struct {
		URL  string
		Port int
	}
	input := strings.NewReader("HOST=localhost\nPORT=8080\nURL=http://${HOST}")
	if err := config.New().FromReader(&cfg, iotest.OneByteReader(input)); err != nil {
		t.Fatal(err)
	}
	if cfg.URL != "http://localhost" || cfg.Port != 8080 {
		t.Fatalf("unexpected configuration: %+v", cfg)
	}
}

func TestFromReaderReadError(t *testing.T) {
	want := errors.New("read failed")
	err := config.New().FromReader(&struct{}{}, iotest.ErrReader(want))
	if !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}

func TestFromReaderValidatesBeforeReading(t *testing.T) {
	input := strings.NewReader("PORT=8080")
	if err := config.New().FromReader(struct{}{}, input); !errors.Is(err, config.ErrInvalidConfigType) {
		t.Fatalf("unexpected error: %v", err)
	}
	if int64(input.Len()) != input.Size() {
		t.Fatal("input was consumed before validation")
	}
}

func TestFromBytes(t *testing.T) {
	input := testdata.ReadInputFile(testdataFile)
	expected := testdata.GetExpectedOutput()

	actual := testdata.Config{}
	if err := config.New().FromBytes(&actual, input); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("\nhave: %v\nwant: %v", actual, expected)
	}
}

func TestFromBytesWithNilInput(t *testing.T) {
	err := config.New().FromBytes(&struct{}{}, nil)
	if err != nil {
		t.Fatal("error not expected")
	}
}

func TestFromJSON(t *testing.T) {
	jsonString := testdata.ReadInputFile("testdata/env.json")
	expected := testdata.GetExpectedJSONOutput()

	var input json.RawMessage
	if err := json.Unmarshal(jsonString, &input); err != nil {
		panic(err)
	}

	actual := testdata.Config{}
	if err := config.New().FromJSON(&actual, input); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("\nhave: %v\nwant: %v", actual, expected)
	}
}

func TestFromJSONWithNilInput(t *testing.T) {
	err := config.New().FromJSON(&struct{}{}, nil)

	if err == nil {
		t.Fatal("error expected")
	}

	if err.Error() != "unexpected end of JSON input" {
		t.Fatal("incorrect error message:", err)
	}
}

func TestFromJSONWithInvalidInput(t *testing.T) {
	input := json.RawMessage(`invalid json`)

	err := config.New().FromJSON(&struct{}{}, input)

	if err == nil {
		t.Fatal("error expected")
	}

	if err.Error() != "invalid character 'i' looking for beginning of value" {
		t.Fatal("incorrect error:", err)
	}
}

func TestWithNilConfigType(t *testing.T) {
	err := config.New().FromFile(nil)

	if err == nil {
		t.Fatal("error expected")
	}

	if err != config.ErrInvalidConfigType {
		t.Fatal("incorrect error:", err)
	}
}

func TestWithValueConfigType(t *testing.T) {
	err := config.New().FromEnv(struct{}{})

	if err == nil {
		t.Fatal("error expected")
	}

	if err != config.ErrInvalidConfigType {
		t.Fatal("incorrect error:", err)
	}
}

func TestWithNonStructConfigType(t *testing.T) {
	var i int
	err := config.New().FromBytes(&i, nil) // nil bytes?

	if err == nil {
		t.Fatal("error expected")
	}

	if err != config.ErrInvalidConfigType {
		t.Fatal("incorrect error:", err)
	}
}

func TestFromJSONWithInvalidConfigType(t *testing.T) {
	var i int
	err := config.New().FromJSON(&i, nil)

	if err == nil {
		t.Fatal("error expected")
	}

	if err != config.ErrInvalidConfigType {
		t.Fatal("incorrect error:", err)
	}
}
