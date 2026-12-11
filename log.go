package logging

import (
	"context"
	"sync"
	"sync/atomic"
)

var (
	// defaultLogger is the global logger until SetLogger replaces it. RegisterLogger
	// swaps its BaseLogger in place, so references taken from GetLogger before
	// registration (eg. by packages that log while the config loads) use the
	// registered BaseLogger too.
	defaultLogger = newLogger(NewStdLogger())
	globalLogger  atomic.Value // loggerHolder
	mu            sync.Mutex
	once          sync.Once
	loggerWasSet  bool
)

// loggerHolder lets atomic.Value store Logger implementations of different concrete types.
type loggerHolder struct{ Logger }

// baseLoggerHolder lets atomic.Value store BaseLogger implementations of different concrete types.
type baseLoggerHolder struct{ BaseLogger }

func init() {
	globalLogger.Store(loggerHolder{defaultLogger})
}

type logger struct {
	baseLog atomic.Value // baseLoggerHolder
}

func newLogger(base BaseLogger) *logger {
	l := new(logger)
	l.baseLog.Store(baseLoggerHolder{base})
	return l
}

func (l *logger) base() BaseLogger {
	return l.baseLog.Load().(baseLoggerHolder).BaseLogger
}

func (l *logger) SetLevel(level Level) {
	l.base().SetLevel(level)
}

func (l *logger) GetLevel() Level {
	return l.base().GetLevel()
}

func (l *logger) Debug(ctx context.Context, args ...interface{}) {
	l.Log(ctx, DebugLevel, 1, args...)
}

func (l *logger) Info(ctx context.Context, args ...interface{}) {
	l.Log(ctx, InfoLevel, 1, args...)
}

func (l *logger) Warn(ctx context.Context, args ...interface{}) {
	l.Log(ctx, WarnLevel, 1, args...)
}

func (l *logger) Error(ctx context.Context, args ...interface{}) {
	l.Log(ctx, ErrorLevel, 1, args...)
}

func (l *logger) Log(ctx context.Context, level Level, skip int, args ...interface{}) {
	if ctx == nil {
		ctx = context.Background()
	}
	base := l.base()
	if base.GetLevel() >= level {
		base.Log(ctx, level, skip+1, args...)
	}
}

// NewLogger creates a new logger with a provided BaseLogger
func NewLogger(log BaseLogger) Logger {
	if log == nil {
		log = NewStdLogger()
	}
	return newLogger(log)
}

// GetLogger returns the global logger
func GetLogger() Logger {
	return globalLogger.Load().(loggerHolder).Logger
}

// SetLogger sets the global logger. A later RegisterLogger call has no effect.
func SetLogger(l Logger) {
	if l != nil {
		mu.Lock()
		defer mu.Unlock()
		globalLogger.Store(loggerHolder{l})
		loggerWasSet = true
	}
}

// RegisterLogger registers a BaseLogger for global use. Only the first call has an
// effect, and only if SetLogger hasn't been called. It takes effect even if the
// global logger was already used, so it can be called after packages that log
// during startup (eg. a config loader).
func RegisterLogger(logger BaseLogger) {
	once.Do(func() {
		mu.Lock()
		defer mu.Unlock()
		if loggerWasSet {
			return
		}
		if logger == nil {
			logger = NewStdLogger()
		}
		defaultLogger.baseLog.Store(baseLoggerHolder{logger})
	})
}
