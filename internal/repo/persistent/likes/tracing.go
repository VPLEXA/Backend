package like

import (
	"context"

	"github.com/evrone/go-clean-template/internal/entity"
	"github.com/evrone/go-clean-template/internal/repo"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const _tracerName = "github.com/evrone/go-clean-template/internal/repo/persistent/like"

// tracedRepo wraps a TaskRepo with OpenTelemetry spans on top of the
// low-level pgx query spans, giving a semantic "TaskRepo.<Method>" view.
type tracedRepo struct {
	next repo.LikeRepo
}

func newTraced(next repo.LikeRepo) repo.LikeRepo {
	return &tracedRepo{next: next}
}

func startSpan(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	return otel.Tracer(_tracerName).Start(ctx, name, trace.WithAttributes(attrs...))
}

func endSpan(span trace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}

	span.End()
}

func (r *tracedRepo) Like(ctx context.Context, like entity.Like) error {
	ctx, span := startSpan(ctx, "LikeRepo:Like")

	err := r.next.Like(ctx, like)
	endSpan(span, err)

	return err
}

func (r *tracedRepo) UnLike(ctx context.Context, id int) error {
	ctx, span := startSpan(ctx, "LikeRepo:UnLike")

	err := r.next.UnLike(ctx, id)
	endSpan(span, err)

	return err
}
