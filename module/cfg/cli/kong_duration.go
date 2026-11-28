package cli

import (
	"regexp"
	"strconv"
	"time"
)

// regexpDurationExt Шаблон поиска единиц интервала времени "d" (сутки) и "w" (недели) со значениями.
var regexpDurationExt = regexp.MustCompile(`([+-]?[0-9]+(?:\.[0-9]+)?)([wd])`)

// ParseDuration Разбор интервала времени: дополнительно к стандартным единицам time.ParseDuration
// поддерживаются единицы "d" (сутки) и "w" (недели).
func ParseDuration(src string) (ret time.Duration, err error) {
	const (
		hoursDay  = 24  // Количество часов в сутках.
		hoursWeek = 168 // Количество часов в неделе.
	)

	if !regexpDurationExt.MatchString(src) {
		if ret, err = time.ParseDuration(src); err != nil {
			return
		}
		return
	}
	// Перевод единиц "d" и "w" в часы, остаток строки разбирается стандартно.
	src = regexpDurationExt.ReplaceAllStringFunc(src, func(seg string) string {
		var (
			num    float64
			factor float64
			errN   error
		)

		if num, errN = strconv.ParseFloat(seg[:len(seg)-1], 64); errN != nil {
			return seg
		}
		factor = hoursDay
		if seg[len(seg)-1] == 'w' {
			factor = hoursWeek
		}

		return strconv.FormatFloat(num*factor, 'f', -1, 64) + "h"
	})
	if ret, err = time.ParseDuration(src); err != nil {
		return
	}

	return
}
