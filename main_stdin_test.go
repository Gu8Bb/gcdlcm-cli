package main

import (
	"strings"
	"testing"
)

func TestScanNumbersMultipleLines(t *testing.T) {
	got, err := scanNumbers(strings.NewReader("12 18\n24\n"))
	if err != nil {
		t.Fatalf("scanNumbers returned error: %v", err)
	}
	want := []int64{12, 18, 24}
	if len(got) != len(want) {
		t.Fatalf("scanNumbers length = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("scanNumbers[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestScanNumbersRejectsBadToken(t *testing.T) {
	if _, err := scanNumbers(strings.NewReader("12 nope")); err == nil {
		t.Fatal("expected scan error")
	}
}
