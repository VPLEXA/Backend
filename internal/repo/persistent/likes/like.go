// Package user implements the Postgres-backed User repository.
package like

import (
	"context"
	"fmt"

	"github.com/evrone/go-clean-template/internal/entity"
	"github.com/evrone/go-clean-template/internal/repo"
	"github.com/evrone/go-clean-template/internal/usercontext"
	"github.com/evrone/go-clean-template/pkg/postgres"
)

// Repo -.
type Repo struct {
	*postgres.Postgres
}

// New returns a User repository instrumented with OpenTelemetry tracing spans.
func New(pg *postgres.Postgres) repo.LikeRepo {
	return newTraced(&Repo{pg})
}

// Like -.
func (r *Repo) Like(ctx context.Context, like entity.Like) error {
	userID, ok := usercontext.UserID(ctx)
	if !ok || userID == "" {
		return entity.ErrMissingUserID
	}
	sql, args, err := r.Builder.
		Insert("likes").
		Columns("user_id, post_id").
		Values(userID, like.PostId).
		ToSql()
	if err != nil {
		return fmt.Errorf("LikeRepo - Like - r.Builder: %w", err)
	}

	_, err = r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("LikeRepo - Like - r.Pool.Exec: %w", err)
	}

	return nil
}

// UnLike -.
func (r *Repo) UnLike(ctx context.Context, id int) error {
	sql, args, err := r.Builder.
		Delete("likes").
		Where("id = ? ", id).
		ToSql()
	if err != nil {
		return fmt.Errorf("LikeRepo - UnLike - r.Builder: %w", err)
	}

	_, err = r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("LikeRepo - UnLike - r.Pool.Exec: %w", err)
	}

	return nil
}
