package api

import (
	"reflect"
	"testing"
)

func TestSplitTargets(t *testing.T) {
	got, err := splitTargets(" https://a.example , api.example.com, ,http://b.example ")
	if err != nil {
		t.Fatalf("expected targets to parse, got %v", err)
	}

	want := []string{"https://a.example", "api.example.com", "http://b.example"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected targets: got %v want %v", got, want)
	}
}

func TestSplitTargetsRejectsEmptyValue(t *testing.T) {
	if _, err := splitTargets(" , , "); err == nil {
		t.Fatal("expected empty targets to fail")
	}
}
