package telemetry

import (
	"context"
	"fmt"
	"time"
)

type Trace struct {
	Name     string
	Started  time.Time
	Finished time.Time
	Fields   map[string]string
}

func Start(ctx context.Context, name string) (context.Context, *Trace) {
	trace := &Trace{Name: name, Started: time.Now().UTC(), Fields: map[string]string{}}
	return context.WithValue(ctx, traceKey{}, trace), trace
}
func Finish(trace *Trace) {
	if trace != nil {
		trace.Finished = time.Now().UTC()
	}
}
func AddField(ctx context.Context, key, value string) {
	if trace, ok := ctx.Value(traceKey{}).(*Trace); ok {
		trace.Fields[key] = value
	}
}
func Describe(trace *Trace) string {
	if trace == nil {
		return ""
	}
	return fmt.Sprintf("%s:%s", trace.Name, trace.Started.Format(time.RFC3339))
}

type traceKey struct{}
