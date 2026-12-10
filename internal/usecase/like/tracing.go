package like

import (
	"context"

	"github.com/evrone/go-clean-template/internal/entity"
	"github.com/evrone/go-clean-template/internal/usecase"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const _tracerName = "github.com/evrone/go-clean-template/internal/usecase/like"

// tracedUseCase wraps a Task usecase with OpenTelemetry spans, closing the
// gap between transport spans (HTTP/gRPC/AMQP/NATS) and repository spans.
type tracedUseCase struct {
	next usecase.Like
}

// newTraced wraps a Task usecase with tracing spans.
func newTraced(next usecase.Like) usecase.Like {
	return &tracedUseCase{next: next}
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

func (t *tracedUseCase) Like(ctx context.Context, like entity.Like) error {
	ctx, span := startSpan(ctx, "LikeUseCase:Like")

	err := t.next.Like(ctx, like)
	endSpan(span, err)

	return err
}

func (t *tracedUseCase) UnLike(ctx context.Context, id int) error {
	ctx, span := startSpan(ctx, "LikeUseCase:UnLike")

	err := t.next.UnLike(ctx, id)
	endSpan(span, err)

	return err
}
