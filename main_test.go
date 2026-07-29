package main

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestParseNumbers(t *testing.T) {
	got, err := parseNumbers([]string{"12", "18 24", " 30 "})
	if err != nil {
		t.Fatalf("parseNumbers returned error: %v", err)
	}
	want := []int64{12, 18, 24, 30}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseNumbers = %v, want %v", got, want)
	}
}

func TestParseNumbersRejectsBadToken(t *testing.T) {
	if _, err := parseNumbers([]string{"12", "x"}); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestScanNumbers(t *testing.T) {
	got, err := scanNumbers(strings.NewReader("12 18\n24\n"))
	if err != nil {
		t.Fatalf("scanNumbers returned error: %v", err)
	}
	want := []int64{12, 18, 24}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("scanNumbers = %v, want %v", got, want)
	}
}

func TestRunWithArguments(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"12", "18", "24"}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	want := "gcd=6\nlcm=72\n"
	if out.String() != want {
		t.Fatalf("output = %q, want %q", out.String(), want)
	}
}

func TestRunWithStdin(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--stdin"}, strings.NewReader("12 18\n24\n"), &out); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	want := "gcd=6\nlcm=72\n"
	if out.String() != want {
		t.Fatalf("output = %q, want %q", out.String(), want)
	}
}

func TestRunHelp(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--help"}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	if !strings.Contains(out.String(), "usage: gcdlcm") {
		t.Fatalf("help output = %q", out.String())
	}
}

func TestRunWithoutNumbers(t *testing.T) {
	var out bytes.Buffer
	if err := run(nil, strings.NewReader(""), &out); err == nil {
		t.Fatal("expected error for empty input")
	}
}
