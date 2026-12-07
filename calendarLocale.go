package qsdl

import (
	"fmt"
	"time"
)

type QCalendarLocale struct {
	Weekdays   [7]string
	MonthNames [12]string
	UseEnglish bool
	TodayText  string
	NowText    string
}

var (
	CalendarLocaleJA = QCalendarLocale{
		Weekdays:   [7]string{"日", "月", "火", "水", "木", "金", "土"},
		MonthNames: [12]string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"},
		UseEnglish: false,
		TodayText:  "今日",
		NowText:    "現在",
	}

	CalendarLocaleEN = QCalendarLocale{
		Weekdays:   [7]string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"},
		MonthNames: [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
		UseEnglish: true,
		TodayText:  "Today",
		NowText:    "Now",
	}
)

func (loc QCalendarLocale) formatYearMonth(year int, month time.Month) string {
	mIdx := clampInt(int(month)-1, 0, 11)
	mName := loc.MonthNames[mIdx]
	if mName == "" {
		mName = fmt.Sprintf("%d", int(month))
	}
	if loc.UseEnglish {
		return fmt.Sprintf("%s %d", mName, year)
	}
	return fmt.Sprintf("%d年 %s", year, mName)
}
