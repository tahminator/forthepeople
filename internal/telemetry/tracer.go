package telemetry

import (
	"context"
	"errors"
	"runtime"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

const maxCallerDepth = 32

type queryStartKey struct{}

type queryStart struct {
	method  RepositoryMethod
	started time.Time
}

var sharedRepositoryPackages = []string{
	"github.com/tahminator/forthepeople/internal/oauthserver",
	"github.com/tahminator/forthepeople/internal/pgkit",
	"github.com/tahminator/forthepeople/internal/pushsub",
	"github.com/tahminator/forthepeople/internal/ratelimit",
	"github.com/tahminator/forthepeople/internal/session",
	"github.com/tahminator/forthepeople/internal/users",
}

type QueryRecorder interface {
	QueryExecuted(method RepositoryMethod, outcome CallOutcome, elapsed time.Duration)
}

type QueryTracer struct {
	recorder QueryRecorder
	packages []string
}

func NewQueryTracer(recorder QueryRecorder, appRepositoryPackages ...string) QueryTracer {
	return QueryTracer{recorder: recorder, packages: append(slices.Clone(sharedRepositoryPackages), appRepositoryPackages...)}
}

func (t QueryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	return t.start(ctx)
}

func (t QueryTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	t.finish(ctx, data.Err)
}

func (t QueryTracer) TraceBatchStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceBatchStartData) context.Context {
	return t.start(ctx)
}

func (QueryTracer) TraceBatchQuery(context.Context, *pgx.Conn, pgx.TraceBatchQueryData) {}

func (t QueryTracer) TraceBatchEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceBatchEndData) {
	t.finish(ctx, data.Err)
}

func (t QueryTracer) start(ctx context.Context) context.Context {
	return context.WithValue(ctx, queryStartKey{}, queryStart{method: callingRepositoryMethod(t.packages), started: time.Now()})
}

func (t QueryTracer) finish(ctx context.Context, err error) {
	start, ok := ctx.Value(queryStartKey{}).(queryStart)
	if !ok {
		return
	}

	outcome := CallSuccess

	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		outcome = CallError
	}

	t.recorder.QueryExecuted(start.method, outcome, time.Since(start.started))
}

func callingRepositoryMethod(packages []string) RepositoryMethod {
	pcs := make([]uintptr, maxCallerDepth)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(3, pcs)])

	for {
		frame, more := frames.Next()

		if method, ok := repositoryMethodOf(frame.Function, packages); ok {
			return method
		}

		if !more {
			return RepositoryMethodOther
		}
	}
}
