package logging

import (
	"context"
	"sync"
	"testing"
)

type recordingLogger struct {
	mu    sync.Mutex
	level Level
	lines [][]interface{}
}

func (r *recordingLogger) Log(ctx context.Context, level Level, skip int, args ...interface{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lines = append(r.lines, args)
}

func (r *recordingLogger) SetLevel(level Level) { r.level = level }
func (r *recordingLogger) GetLevel() Level      { return r.level }

func (r *recordingLogger) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.lines)
}

func resetGlobals() {
	defaultLogger = newLogger(NewStdLogger())
	globalLogger.Store(loggerHolder{defaultLogger})
	once = sync.Once{}
	loggerWasSet = false
}

func TestRegisterLoggerAfterGlobalLoggerWasUsed(t *testing.T) {
	resetGlobals()
	ctx := context.Background()
	Info(ctx, "msg", "logged before RegisterLogger, eg. by a config loader")
	earlierRef := GetLogger()

	registered := &recordingLogger{level: InfoLevel}
	RegisterLogger(registered)
	Warn(ctx, "msg", "via package func")
	earlierRef.Warn(ctx, "msg", "via reference taken before RegisterLogger")

	if got := registered.count(); got != 2 {
		t.Errorf("registered logger got %d lines, want 2", got)
	}
}

func TestRegisterLoggerOnlyFirstCallTakesEffect(t *testing.T) {
	resetGlobals()
	first := &recordingLogger{level: InfoLevel}
	second := &recordingLogger{level: InfoLevel}

	RegisterLogger(first)
	RegisterLogger(second)
	Info(context.Background(), "msg", "hello")

	if got := first.count(); got != 1 {
		t.Errorf("first logger got %d lines, want 1", got)
	}
	if got := second.count(); got != 0 {
		t.Errorf("second logger got %d lines, want 0", got)
	}
}

func TestRegisterLoggerAfterSetLoggerHasNoEffect(t *testing.T) {
	resetGlobals()
	set := &recordingLogger{level: InfoLevel}
	registered := &recordingLogger{level: InfoLevel}

	SetLogger(NewLogger(set))
	RegisterLogger(registered)
	Info(context.Background(), "msg", "hello")

	if got := set.count(); got != 1 {
		t.Errorf("logger from SetLogger got %d lines, want 1", got)
	}
	if got := registered.count(); got != 0 {
		t.Errorf("registered logger got %d lines, want 0", got)
	}
}

func TestSetLoggerCanRestoreTheDefaultLogger(t *testing.T) {
	resetGlobals()
	orig := GetLogger()
	capture := &recordingLogger{level: InfoLevel}

	SetLogger(NewLogger(capture))
	SetLogger(orig)
	Info(context.Background(), "msg", "hello")

	if got := capture.count(); got != 0 {
		t.Errorf("capture logger got %d lines after restore, want 0", got)
	}
}

// Run with -race: logging from other goroutines while RegisterLogger swaps the logger.
func TestRegisterLoggerWhileLoggingConcurrently(t *testing.T) {
	resetGlobals()
	registered := &recordingLogger{level: InfoLevel}
	silenced := &recordingLogger{level: ErrorLevel}
	defaultLogger.baseLog.Store(baseLoggerHolder{silenced})

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				Info(context.Background(), "msg", "concurrent")
			}
		}()
	}
	RegisterLogger(registered)
	wg.Wait()
	Info(context.Background(), "msg", "after register")

	if registered.count() == 0 {
		t.Error("registered logger got no lines")
	}
}
