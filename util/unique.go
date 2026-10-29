package util

import (
	"fmt"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"
)

const (
	defaultLength = 18
	maxLength     = 36
)

func Unique(args ...any) string {
	now := gtime.Now()
	length := defaultLength
	prefix := ""

	for _, arg := range args {
		switch value := arg.(type) {
		case int:
			length = value
		case string:
			prefix = value
		}
	}

	id := prefix + now.Format("y") + fmt.Sprintf("%03d", now.DayOfYear()) + now.Format("Hisu")
	if length < len(id) || length > maxLength {
		panic(fmt.Sprintf("unique: length for ID is invalid (must be within %d-%d)", len(id), maxLength))
	}

	return id + grand.Digits(length-len(id))
}
