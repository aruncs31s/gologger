package gologger

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm/logger"
)

// GormLogger adapts gologger's zap logger to GORM v2's logger.Interface.
//
// Use it directly as the logger when opening a database:
//
//	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: gologger.GormLogger})
//
// Or create a customized instance with NewGormLogger.
type GormLoggerImpl struct {
	Config logger.Config
}

// GormLogger is the package-level default GORM logger.
var GormLogger = NewGormLogger()

// NewGormLogger creates a GORM logger backed by gologger.
func NewGormLogger(config ...logger.Config) *GormLoggerImpl {
	cfg := logger.Config{
		SlowThreshold:             200 * time.Millisecond,
		LogLevel:                  logger.Warn,
		IgnoreRecordNotFoundError: false,
		Colorful:                  false,
	}
	if len(config) > 0 {
		cfg = config[0]
	}
	return &GormLoggerImpl{Config: cfg}
}

// LogMode implements logger.Interface. It returns a shallow copy with the new level.
func (l *GormLoggerImpl) LogMode(level logger.LogLevel) logger.Interface {
	newLogger := *l
	newLogger.Config.LogLevel = level
	return &newLogger
}

// Info implements logger.Interface.
func (l *GormLoggerImpl) Info(ctx context.Context, msg string, data ...interface{}) {
	if l.Config.LogLevel >= logger.Info {
		getZapLogger(ctx).Info(fmt.Sprintf(msg, data...))
	}
}

// Warn implements logger.Interface.
func (l *GormLoggerImpl) Warn(ctx context.Context, msg string, data ...interface{}) {
	if l.Config.LogLevel >= logger.Warn {
		getZapLogger(ctx).Warn(fmt.Sprintf(msg, data...))
	}
}

// Error implements logger.Interface.
func (l *GormLoggerImpl) Error(ctx context.Context, msg string, data ...interface{}) {
	if l.Config.LogLevel >= logger.Error {
		getZapLogger(ctx).Error(fmt.Sprintf(msg, data...))
	}
}

// Trace implements logger.Interface. It logs SQL execution with duration and row count.
func (l *GormLoggerImpl) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	if l.Config.LogLevel <= logger.Silent {
		return
	}

	elapsed := time.Since(begin)
	rowsText := "-"

	sql, rows := fc()
	if rows != -1 {
		rowsText = fmt.Sprintf("%d", rows)
	}

	fields := []zap.Field{
		zap.String("sql", sql),
		zap.String("rows", rowsText),
		zap.Duration("elapsed", elapsed),
	}

	zlog := getZapLogger(ctx)
	switch {
	case err != nil && l.Config.LogLevel >= logger.Error &&
		(!errors.Is(err, logger.ErrRecordNotFound) || !l.Config.IgnoreRecordNotFoundError):
		zlog.Error("gorm query failed", append(fields, zap.Error(err))...)
	case elapsed > l.Config.SlowThreshold && l.Config.SlowThreshold != 0 && l.Config.LogLevel >= logger.Warn:
		zlog.Warn("gorm slow query", append(fields, zap.Duration("threshold", l.Config.SlowThreshold))...)
	case l.Config.LogLevel == logger.Info:
		zlog.Info("gorm query", fields...)
	}
}

// getZapLogger returns the logger from ctx if one was attached with WithZapLogger,
// otherwise it returns the package-level zap logger.
func getZapLogger(ctx context.Context) *zap.Logger {
	if ctx == nil {
		InitLogger()
		return internalLog
	}
	if zlog, ok := ctx.Value(zapLoggerKey{}).(*zap.Logger); ok && zlog != nil {
		return zlog
	}
	InitLogger()
	return internalLog
}

type zapLoggerKey struct{}

// WithZapLogger returns a context carrying a zap logger for GORM logging.
func WithZapLogger(ctx context.Context, zlog *zap.Logger) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, zapLoggerKey{}, zlog)
}

var _ logger.Interface = (*GormLoggerImpl)(nil)
