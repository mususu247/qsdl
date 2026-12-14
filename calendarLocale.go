package qsdl

import (
	"fmt"
	"time"
)

type QCalendarLocale struct {
	weekdays   [7]string
	monthNames [12]string
	useEnglish bool
	todayText  string
	nowText    string
}

var (
	CalendarLocaleJA = QCalendarLocale{
		weekdays:   [7]string{"日", "月", "火", "水", "木", "金", "土"},
		monthNames: [12]string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"},
		useEnglish: false,
		todayText:  "今日",
		nowText:    "現在",
	}

	CalendarLocaleEN = QCalendarLocale{
		weekdays:   [7]string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"},
		monthNames: [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
		useEnglish: true,
		todayText:  "Today",
		nowText:    "Now",
	}
)

func (loc QCalendarLocale) formatYearMonth(year int, month time.Month) string {
	mIdx := clampInt(int(month)-1, 0, 11)
	mName := loc.monthNames[mIdx]
	if mName == "" {
		mName = fmt.Sprintf("%d", int(month))
	}
	if loc.useEnglish {
		return fmt.Sprintf("%s %d", mName, year)
	}
	return fmt.Sprintf("%d年 %s", year, mName)
}
