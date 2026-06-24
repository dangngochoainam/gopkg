package gormhelper

import (
	"time"

	"gorm.io/gorm/logger"
)

type GormHelperOption func(*gormHelperOptions)

type gormHelperOptions struct {
	logLevel        logger.LogLevel
	slowThreshold   time.Duration
	maxIdleConns    int
	maxOpenConns    int
	connMaxLifetime time.Duration
	connMaxIdleTime time.Duration
	autoMigrate     []interface{}
}

func defaultOptions() *gormHelperOptions {
	return &gormHelperOptions{
		logLevel:        logger.Warn,
		slowThreshold:   200 * time.Millisecond,
		maxIdleConns:    10,
		maxOpenConns:    50,
		connMaxLifetime: time.Hour,
		connMaxIdleTime: 10 * time.Minute,
	}
}

func WithLogLevel(level logger.LogLevel) GormHelperOption {
	return func(o *gormHelperOptions) {
		o.logLevel = level
	}
}

func WithSlowThreshold(d time.Duration) GormHelperOption {
	return func(o *gormHelperOptions) {
		o.slowThreshold = d
	}
}

func WithMaxIdleConns(n int) GormHelperOption {
	return func(o *gormHelperOptions) {
		o.maxIdleConns = n
	}
}

func WithMaxOpenConns(n int) GormHelperOption {
	return func(o *gormHelperOptions) {
		o.maxOpenConns = n
	}
}

func WithConnMaxLifetime(d time.Duration) GormHelperOption {
	return func(o *gormHelperOptions) {
		o.connMaxLifetime = d
	}
}

func WithConnMaxIdleTime(d time.Duration) GormHelperOption {
	return func(o *gormHelperOptions) {
		o.connMaxIdleTime = d
	}
}

func WithAutoMigrate(models ...interface{}) GormHelperOption {
	return func(o *gormHelperOptions) {
		o.autoMigrate = append(o.autoMigrate, models...)
	}
}
