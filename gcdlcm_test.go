package main

import "testing"

func TestGCDList(t *testing.T) {
	cases := []struct {
		name   string
		values []int64
		want   int64
	}{
		{"pair", []int64{12, 18}, 6},
		{"three", []int64{12, 18, 24}, 6},
		{"coprime", []int64{9, 28}, 1},
		{"negative", []int64{-12, 18}, 6},
		{"zero", []int64{0, 0}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := GCD(tc.values...)
			if err != nil {
				t.Fatalf("GCD returned error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("GCD(%v) = %d, want %d", tc.values, got, tc.want)
			}
		})
	}
}

func TestGCDEmpty(t *testing.T) {
	if _, err := GCD(); err == nil {
		t.Fatal("expected error for empty input")
	}
}

func TestLCMList(t *testing.T) {
	cases := []struct {
		name   string
		values []int64
		want   int64
	}{
		{"pair", []int64{4, 6}, 12},
		{"three", []int64{12, 18, 24}, 72},
		{"coprime", []int64{9, 28}, 252},
		{"negative", []int64{-4, 6}, 12},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := LCM(tc.values...)
			if err != nil {
				t.Fatalf("LCM returned error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("LCM(%v) = %d, want %d", tc.values, got, tc.want)
			}
		})
	}
}

func TestLCMZero(t *testing.T) {
	got, err := LCM(12, 0, 18)
	if err != nil {
		t.Fatalf("LCM returned error: %v", err)
	}
	if got != 0 {
		t.Fatalf("LCM with zero = %d, want 0", got)
	}
}

func TestLCMEmpty(t *testing.T) {
	if _, err := LCM(); err == nil {
		t.Fatal("expected error for empty input")
	}
}
