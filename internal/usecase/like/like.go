package like

import (
	"context"
	"fmt"

	"github.com/evrone/go-clean-template/internal/entity"
	"github.com/evrone/go-clean-template/internal/repo"
	"github.com/evrone/go-clean-template/internal/usecase"
)

// UseCase -.
type UseCase struct {
	repo repo.LikeRepo
}

// New returns a User usecase instrumented with OpenTelemetry tracing spans.
func New(r repo.LikeRepo) usecase.Like {
	return newTraced(&UseCase{
		repo: r,
	})
}

// Like -.
func (uc *UseCase) Like(ctx context.Context, like entity.Like) error {
	err := uc.repo.Like(ctx, like)
	if err != nil {
		return fmt.Errorf("LikeUseCase - Like - uc.repo.Like: %w", err)
	}

	return nil
}

// UnLike -.
func (uc *UseCase) UnLike(ctx context.Context, id int) error {
	err := uc.repo.UnLike(ctx, id)
	if err != nil {
		return fmt.Errorf("LikeUseCase - UnLike - uc.repo.UnLike: %w", err)
	}

	return nil
}
