package util

import (
	"fmt"
	"math"
	"strings"
)

// FormatSize converts bytes to a human-readable string (B, KB, MB, GB).
func FormatSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

// FormatNumber formats an int64 with comma separators (e.g. 1,234,567).
func FormatNumber(n int64) string {
	s := fmt.Sprintf("%d", n)
	if n < 0 {
		// handle negative: remove leading minus, format, re-add
		s = fmt.Sprintf("%d", -n)
		return "-" + insertCommas(s)
	}
	return insertCommas(s)
}

// insertCommas inserts commas every three digits from the right.
func insertCommas(s string) string {
	n := len(s)
	if n <= 3 {
		return s
	}
	var b strings.Builder
	rem := n % 3
	if rem > 0 {
		b.WriteString(s[:rem])
		if n > rem {
			b.WriteByte(',')
		}
	}
	for i := rem; i < n; i += 3 {
		b.WriteString(s[i : i+3])
		if i+3 < n {
			b.WriteByte(',')
		}
	}
	return b.String()
}

// EscapeCSV wraps s in double-quotes if it contains a comma, newline, or
// double-quote. Any double-quotes within the string are doubled ("").
func EscapeCSV(s string) string {
	if strings.ContainsAny(s, ",\n\r\"") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}

// SizeUnit returns the unit (B, KB, MB or GB) in which maxBytes is shown with
// at least one integer digit. A report column uses a single unit chosen from
// its largest value, so that digits line up between rows.
func SizeUnit(maxBytes int64) string {
	switch {
	case maxBytes >= 1024*1024*1024:
		return "GB"
	case maxBytes >= 1024*1024:
		return "MB"
	case maxBytes >= 1024:
		return "KB"
	default:
		return "B"
	}
}

// FormatSizeIn formats bytes as a bare number in the given unit (B, KB, MB or
// GB) with the same precision as FormatSize and comma separators, without the
// unit suffix. A non-zero size that would round to zero is shown as "<0.1"
// (or "<0.01") so that it is never confused with a true zero.
func FormatSizeIn(bytes int64, unit string) string {
	div, dec := float64(1), 0
	switch unit {
	case "KB":
		div, dec = 1024, 1
	case "MB":
		div, dec = 1024*1024, 1
	case "GB":
		div, dec = 1024*1024*1024, 2
	}
	return formatDecimal(float64(bytes)/div, dec, bytes > 0)
}

// Percent returns part as a percentage of total. ok is false when total is not
// positive, i.e. the share is unknown (not zero).
func Percent(part, total int64) (pct float64, ok bool) {
	if total <= 0 {
		return 0, false
	}
	return float64(part) * 100 / float64(total), true
}

// FormatPercent formats a percentage with one decimal place. A positive value
// that would round to 0.0 is shown as "<0.1".
func FormatPercent(pct float64) string {
	return formatDecimal(pct, 1, pct > 0)
}

// formatDecimal formats v with dec decimals and comma-grouped integer digits.
// If nonZero is true and v rounds to zero, "<" and the smallest step is returned.
func formatDecimal(v float64, dec int, nonZero bool) string {
	scale := math.Pow(10, float64(dec))
	rounded := math.Round(v*scale) / scale
	if nonZero && rounded == 0 {
		return fmt.Sprintf("<%.*f", dec, 1/scale)
	}
	s := fmt.Sprintf("%.*f", dec, rounded)
	intPart, frac := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart, frac = s[:i], s[i:]
	}
	var n int64
	fmt.Sscanf(intPart, "%d", &n)
	return FormatNumber(n) + frac
}
