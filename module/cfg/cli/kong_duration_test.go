package cli

import (
	"testing"
	"time"
)

// TestParseDuration Разбор интервалов времени с единицами "d" и "w".
func TestParseDuration(t *testing.T) {
	const (
		tplParseError    = "ParseDuration(%q) вернул неожиданную ошибку: %v."
		tplParseMismatch = "ParseDuration(%q) вернул %v, ожидалось %v."
		tplParseNoError  = "ParseDuration(%q) не вернул ожидаемую ошибку."
	)
	var (
		res time.Duration
		err error
		n   int
	)

	// Штатные значения, включая единицы "d" и "w".
	for n = range []struct {
		src string
		exp time.Duration
	}{
		{"1h", time.Hour},
		{"90m", 90 * time.Minute},
		{"1h30m", 90 * time.Minute},
		{"4w", 4 * 168 * time.Hour},
		{"2d", 48 * time.Hour},
		{"1w2d", 216 * time.Hour},
		{"1.5w", 252 * time.Hour},
		{"0.5d", 12 * time.Hour},
		{"-4w", -672 * time.Hour},
		{"1w1d1h", 193 * time.Hour},
	} {
		tc := []struct {
			src string
			exp time.Duration
		}{
			{"1h", time.Hour},
			{"90m", 90 * time.Minute},
			{"1h30m", 90 * time.Minute},
			{"4w", 4 * 168 * time.Hour},
			{"2d", 48 * time.Hour},
			{"1w2d", 216 * time.Hour},
			{"1.5w", 252 * time.Hour},
			{"0.5d", 12 * time.Hour},
			{"-4w", -672 * time.Hour},
			{"1w1d1h", 193 * time.Hour},
		}[n]
		if res, err = ParseDuration(tc.src); err != nil {
			t.Fatalf(tplParseError, tc.src, err)
		}
		if res != tc.exp {
			t.Errorf(tplParseMismatch, tc.src, res, tc.exp)
		}
	}
	// Ожидаемые ошибки разбора.
	for _, src := range []string{"", "w", "4x", "4ww"} {
		if _, err = ParseDuration(src); err == nil {
			t.Errorf(tplParseNoError, src)
		}
	}
}
