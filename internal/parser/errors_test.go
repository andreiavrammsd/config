package parser_test

import (
	"strings"
	"testing"

	"github.com/andreiavrammsd/config/internal/parser"
)

func TestParseErrors(t *testing.T) {
	input := "# ignored=comment\r\nBROKEN # comment\r\nOK=valid\nBAD='secret\"\n=hidden\rEND=\"open"
	vars := make(map[string]string)
	envParser := parser.New()
	err := envParser.Parse(strings.NewReader(input), vars)
	want := "line 2: missing '='\nline 4: mismatched quotes\nline 5: missing variable name\nline 6: unterminated quote"
	if err == nil || err.Error() != want {
		t.Fatalf("got %v, want %s", err, want)
	}
	if len(vars) != 1 || vars["OK"] != "valid" {
		t.Fatalf("unexpected variables: %v", vars)
	}
	if err := envParser.Parse(strings.NewReader("A=1"), vars); err != nil {
		t.Fatal(err)
	}
}

func TestParseErrorAfterMultiline(t *testing.T) {
	input := "A='first\r\nsecond'\r\n# ignore=\nBROKEN"
	err := parser.New().Parse(strings.NewReader(input), make(map[string]string))
	if err == nil || err.Error() != "line 4: missing '='" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseMixedQuotes(t *testing.T) {
	input := "EE4='[this looks like json]\"\nEE5=\"[this looks like json]'\nOK=\"a 'pair'\nnext\""
	vars := make(map[string]string)
	err := parser.New().Parse(strings.NewReader(input), vars)
	if err == nil || err.Error() != "line 1: mismatched quotes\nline 2: mismatched quotes" {
		t.Fatalf("unexpected error: %v", err)
	}
	assertVar(t, vars, "OK", "a 'pair'\nnext")
}
