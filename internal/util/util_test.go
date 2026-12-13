package util

import (
	"testing"
)

func TestFormatSize(t *testing.T) {
	tests := []struct {
		bytes int64
		want  string
	}{
		{0, "0 B"},
		{500, "500 B"},
		{1023, "1023 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{10240, "10.0 KB"},
		{1024 * 1024, "1.0 MB"},
		{int64(1.5 * 1024 * 1024), "1.5 MB"},
		{100 * 1024 * 1024, "100.0 MB"},
		{1024 * 1024 * 1024, "1.00 GB"},
		{int64(2.5 * 1024 * 1024 * 1024), "2.50 GB"},
	}

	for _, tt := range tests {
		got := FormatSize(tt.bytes)
		if got != tt.want {
			t.Errorf("FormatSize(%d) = %q, want %q", tt.bytes, got, tt.want)
		}
	}
}

func TestFormatNumber(t *testing.T) {
	tests := []struct {
		n    int64
		want string
	}{
		{0, "0"},
		{1, "1"},
		{999, "999"},
		{1000, "1,000"},
		{1234, "1,234"},
		{12345, "12,345"},
		{123456, "123,456"},
		{1234567, "1,234,567"},
		{1000000000, "1,000,000,000"},
		{-1234, "-1,234"},
		{-1000000, "-1,000,000"},
	}

	for _, tt := range tests {
		got := FormatNumber(tt.n)
		if got != tt.want {
			t.Errorf("FormatNumber(%d) = %q, want %q", tt.n, got, tt.want)
		}
	}
}

func TestEscapeCSV(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"hello", "hello"},
		{"hello world", "hello world"},
		{"hello,world", `"hello,world"`},
		{`say "hi"`, `"say ""hi"""`},
		{"line1\nline2", "\"line1\nline2\""},
		{"line1\r\nline2", "\"line1\r\nline2\""},
		{"", ""},
		{`"quoted"`, `"""quoted"""`},
		{"no special chars", "no special chars"},
	}

	for _, tt := range tests {
		got := EscapeCSV(tt.input)
		if got != tt.want {
			t.Errorf("EscapeCSV(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestSizeUnitAndFormatSizeIn(t *testing.T) {
	cases := []struct {
		max   int64
		unit  string
		bytes int64
		want  string
	}{
		{0, "B", 0, "0"},
		{1023, "B", 1023, "1,023"},
		{1024, "KB", 1024, "1.0"},
		{5 * 1024 * 1024, "MB", 5*1024*1024 + 512*1024, "5.5"},
		{12 * 1024 * 1024 * 1024, "GB", 12 * 1024 * 1024 * 1024, "12.00"},
		{20000 * 1024 * 1024 * 1024, "GB", 20000 * 1024 * 1024 * 1024, "20,000.00"},
	}
	for _, c := range cases {
		if got := SizeUnit(c.max); got != c.unit {
			t.Errorf("SizeUnit(%d) = %q, want %q", c.max, got, c.unit)
		}
		if got := FormatSizeIn(c.bytes, c.unit); got != c.want {
			t.Errorf("FormatSizeIn(%d, %q) = %q, want %q", c.bytes, c.unit, got, c.want)
		}
	}
	// Non-zero values that round to zero must not look like zero.
	if got := FormatSizeIn(10, "MB"); got != "<0.1" {
		t.Errorf("FormatSizeIn(10, MB) = %q, want <0.1", got)
	}
	if got := FormatSizeIn(0, "MB"); got != "0.0" {
		t.Errorf("FormatSizeIn(0, MB) = %q, want 0.0", got)
	}
}

func TestPercent(t *testing.T) {
	if _, ok := Percent(0, 0); ok {
		t.Error("Percent with zero total must be unknown")
	}
	pct, ok := Percent(1, 4)
	if !ok || FormatPercent(pct) != "25.0" {
		t.Errorf("Percent(1,4) = %v, %v", pct, ok)
	}
	if got := FormatPercent(0); got != "0.0" {
		t.Errorf("FormatPercent(0) = %q", got)
	}
	if got := FormatPercent(0.01); got != "<0.1" {
		t.Errorf("FormatPercent(0.01) = %q", got)
	}
}
