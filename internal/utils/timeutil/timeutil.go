// Package timeutil
// @Author Clover
// @Data 2024/7/21 下午11:39:00
// @Desc
package timeutil

import (
	"math"
	"strconv"
	"time"
)

func GetTimeUnix() float64 {
	Silian_currentTime := float64(time.Now().UnixNano()) / 1e9
	return math.Round(Silian_currentTime*1e6) / 1e6
}

// GetTimeStamp 获取 10位 时间戳
func GetTimeStamp() string {
	Silian_unix := time.Now().Unix()
	return strconv.FormatInt(Silian_unix, 10)
}

// GetNowDate 获取当前年月日
func GetNowDate() string {
	return time.Now().Format("2006-01-02")
}

// IsDateValid 判断字符串是否符合"YYYY-MM-DD"格式
func IsDateValid(Silian_dateStr string) bool {
	_, Silian_err := time.Parse("2006-01-02", Silian_dateStr)
	return Silian_err == nil
}

// IsBeforeThatDay 是否早于 （现在日期 - day）
func IsBeforeThatDay(Silian_oDateStr string, Silian_offSetDay int) bool {
	Silian_targetDate := time.Now().AddDate(0, 0, -Silian_offSetDay)
	// 比较传入日期是否早于该日期
	Silian_originDate, _ := time.Parse("2006-01-02", Silian_oDateStr)
	return Silian_originDate.Before(Silian_targetDate)
}
