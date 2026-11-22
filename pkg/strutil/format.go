// SPDX-License-Identifier: MIT
// Copyright (C) 2019 WuPeng <wup364@outlook.com>.

// 字符串处理工具

package strutil

import "strconv"

// formatDuration 将秒数格式化为紧凑时长文本, 按 d/h/m/s 逐级保留两级,
// 例如 "10d3h"、"12h05m"、"3m20s"、"45s"
func FormatDuration(sec int64) string {
	if sec < 0 {
		sec = 0
	}
	var a [24]byte
	buf := a[:0]
	switch {
	case sec >= 86400:
		buf = strconv.AppendInt(buf, sec/86400, 10)
		buf = append(buf, 'd')
		buf = strconv.AppendInt(buf, sec%86400/3600, 10)
		return string(append(buf, 'h'))
	case sec >= 3600:
		buf = strconv.AppendInt(buf, sec/3600, 10)
		buf = append(buf, 'h')
		if m := sec % 3600 / 60; m < 10 {
			buf = append(buf, '0')
		}
		buf = strconv.AppendInt(buf, sec%3600/60, 10)
		return string(append(buf, 'm'))
	case sec >= 60:
		buf = strconv.AppendInt(buf, sec/60, 10)
		buf = append(buf, 'm')
		if s := sec % 60; s < 10 {
			buf = append(buf, '0')
		}
		buf = strconv.AppendInt(buf, sec%60, 10)
		return string(append(buf, 's'))
	default:
		buf = strconv.AppendInt(buf, sec, 10)
		return string(append(buf, 's'))
	}
}
