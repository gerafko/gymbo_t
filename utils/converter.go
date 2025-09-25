package utils

import (
	"strings"
	"time"
)

func StrToTime(str string) (time.Time, error) {
	formattedDate := strings.Replace(str, ".", "-", -1)

	return time.Parse("02-01-2006", formattedDate)
}
