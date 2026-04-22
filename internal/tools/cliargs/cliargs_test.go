package cliargs

import (
	"reflect"
	"testing"
)

func TestSplitPreservesQuotedSegments(t *testing.T) {
	got, err := Split(`-H "X-Test: hello world" --match-regex "(?i)admin|login"`)
	if err != nil {
		t.Fatalf("expected quoted args to parse, got %v", err)
	}

	want := []string{"-H", "X-Test: hello world", "--match-regex", "(?i)admin|login"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected args: got %v want %v", got, want)
	}
}

func TestSplitRejectsBrokenQuotes(t *testing.T) {
	if _, err := Split(`--header "missing`); err == nil {
		t.Fatal("expected invalid quoted args to fail")
	}
}
