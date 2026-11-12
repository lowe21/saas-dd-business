package util

import (
	"fmt"
	"time"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
)

const (
	defaultLength = 20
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

	id := fmt.Sprintf("%s%03d%05d%06d", now.Format("y"), now.DayOfYear()+1, now.Hour()*3600+now.Minute()*60+now.Second(), now.Microsecond())
	if length < len(id) || length > maxLength {
		panic(fmt.Sprintf("unique: length for ID is invalid (must be within %d-%d)", len(id), maxLength))
	}

	return id + grand.Digits(length-len(id))
}

func ParseUnique(id string) *gtime.Time {
	if len(id) >= 16 && gstr.IsNumeric(id) {
		year := gconv.Int(fmt.Sprintf("20%s", id[:2]))
		days := gconv.Int(id[2:5])
		seconds := gconv.Int(id[5:10])
		microseconds := gconv.Int(id[10:16])

		maxDays := time.Date(year, 12, 31, 0, 0, 0, 0, time.Local).YearDay()
		maxSeconds := 86400

		if days > 0 && days <= maxDays && seconds < maxSeconds {
			return gtime.NewFromTime(time.Date(year, 1, 1, 0, 0, 0, 0, time.Local).
				AddDate(0, 0, days-1).
				Add(time.Duration(seconds)*time.Second + time.Duration(microseconds)*time.Microsecond),
			)
		}
	}

	return gtime.New()
}
