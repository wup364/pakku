// SPDX-License-Identifier: MIT
// Copyright (C) 2019 WuPeng <wup364@outlook.com>.

package logs

import "io"

// Logger 包装成接口的日志, 也可以直接用包名调用, 例如: logs.Debug
var Logger LoggerI = loggerImpl{}

// SetOutput 设置输出-info, warn, debug, error
func SetOutput(w io.Writer) {
	logD.SetOutput(w)
	logE.SetOutput(w)
	logI.SetOutput(w)
	logW.SetOutput(w)
	logEStack.SetOutput(w)
}

// SetLoggerLevel NONE DEBUG INFO WARN ERROR
func SetLoggerLevel(lv LoggerLeve) {
	loggerLeve = lv
}

// LoggerI 包装成接口的日志
type LoggerI interface {
	// Debug 记录 debug 级别日志
	Debug(msg string)
	// Info 记录 info 级别日志
	Info(msg string)
	// Warn 记录 warn 级别日志
	Warn(msg string)
	// Error 记录 error 级别日志
	Error(msg string)
	// Debugf 格式化记录 debug 级别日志
	Debugf(format string, args ...any)
	// Infof 格式化记录 info 级别日志
	Infof(format string, args ...any)
	// Warnf 格式化记录 warn 级别日志
	Warnf(format string, args ...any)
	// Errorf 格式化记录 error 级别日志
	Errorf(format string, args ...any)
}

// loggerImpl 日志
type loggerImpl struct {
}

// Debug 记录 debug 级别日志
func (l loggerImpl) Debug(msg string) {
	Debug(msg)
}

// Info 记录 info 级别日志
func (l loggerImpl) Info(msg string) {
	Info(msg)
}

// Warn 记录 warn 级别日志
func (l loggerImpl) Warn(msg string) {
	Warn(msg)
}

// Error 记录 error 级别日志
func (l loggerImpl) Error(msg string) {
	Error(msg)
}

// Debugf 格式化记录 debug 级别日志
func (l loggerImpl) Debugf(format string, args ...any) {
	Debugf(format, args...)
}

// Infof 格式化记录 info 级别日志
func (l loggerImpl) Infof(format string, args ...any) {
	Infof(format, args...)
}

// Warnf 格式化记录 warn 级别日志
func (l loggerImpl) Warnf(format string, args ...any) {
	Warnf(format, args...)
}

// Errorf 格式化记录 error 级别日志
func (l loggerImpl) Errorf(format string, args ...any) {
	Errorf(format, args...)
}
