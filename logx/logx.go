package logx

import (
	"context"
	"runtime"
	"strings"
	"sync"

	"github.com/xoctopus/x/logx/internal"
)

type Logger interface {
	Start(ctx context.Context, name string, kvs ...any) (context.Context, Logger)
	End()

	With(kvs ...any) Logger

	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(err error)
	Error(err error)
}

type Printer interface {
	Print(string)
	Printf(string, ...any)
}

// Start starts span with name and kvs
func Start(ctx context.Context, name string, kvs ...any) (context.Context, Logger) {
	return From(ctx).Start(ctx, name, kvs...)
}

var pcs = sync.Pool{New: func() any { return new([1]uintptr) }}

// Enter enters and starts span with caller string and kvs
// Performance Note: to avoid the overhead of runtime.Caller, refrain from using
// this function in performance-sensitive paths.
func Enter(ctx context.Context, kvs ...any) (context.Context, Logger) {
	//	pc, _, _, _ := runtime.Caller(1)
	pc := pcs.Get().(*[1]uintptr)
	defer pcs.Put(pc)

	runtime.Callers(2, pc[:])

	name := runtime.FuncForPC(pc[0]).Name()
	if idx := strings.LastIndex(name, "/"); idx != -1 {
		name = name[idx+1:]
	}
	return From(ctx).Start(ctx, name, kvs...)
}

var (
	NewRawStdLogger  = internal.NawStdLogger
	StdLogger        = internal.StdLogger
	StdDiscardLogger = internal.StdDiscardLogger
	ZapLogger        = internal.ZapLogger
	ZapDiscardLogger = internal.ZapDiscardLogger
)
