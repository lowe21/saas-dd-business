package util

import (
	"fmt"
	"time"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gregex"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
)

const (
	defaultLength = 20
	minLength     = 16
	maxLength     = 36
)

func Unique(args ...any) string {
	now := gtime.Now()
	length := defaultLength

	for _, arg := range args {
		switch value := arg.(type) {
		case *gtime.Time:
			if value != nil && !value.IsZero() {
				now = value
			}
		case int:
			length = value
		}
	}

	if length < minLength || length > maxLength {
		panic(fmt.Sprintf("unique: length for ID is invalid (must be within %d-%d)", minLength, maxLength))
	}

	id := fmt.Sprintf("%s%03d%05d%06d", now.Format("y"), now.DayOfYear()+1, now.Hour()*3600+now.Minute()*60+now.Second(), now.Microsecond())

	return id + grand.Digits(length-len(id))
}

func ParseUnique(id string) *gtime.Time {
	if len(id) >= minLength && len(id) <= maxLength && gregex.IsMatchString(`^[0-9]+$`, id) {
		year := 2000 + gconv.Int(id[:2])
		days := gconv.Int(id[2:5])
		seconds := gconv.Int(id[5:10])
		microseconds := gconv.Int(id[10:16])
		maxDays := time.Date(year, 12, 31, 0, 0, 0, 0, time.Local).YearDay()
		maxSeconds := 86400

		if days > 0 && days <= maxDays && seconds < maxSeconds {
			return gtime.NewFromTime(time.Date(year, 1, days, seconds/3600, seconds/60%60, seconds%60, microseconds*1000, time.Local))
		}
	}

	return gtime.New()
}
