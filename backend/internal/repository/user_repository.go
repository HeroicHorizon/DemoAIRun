// Package repository persists users.
package repository

import (
	"context"
	"time"

	"forgeflow/usermgmt/internal/model"
)

// UserRepository is the persistence contract used by the service layer.
type UserRepository interface {
	Create(ctx context.Context, u *model.User) error
	GetByID(ctx context.Context, id string) (*model.User, error)
	List(ctx context.Context, q model.ListQuery) ([]model.User, int64, error)
	// Export calls fn for every user matching q (search and status), without paging.
	Export(ctx context.Context, q model.ListQuery, fn func(model.User) error) error
	Update(ctx context.Context, u *model.User) error
	SetStatus(ctx context.Context, id, status string, updatedAt time.Time) (*model.User, error)
	Delete(ctx context.Context, id string) error
	Stats(ctx context.Context) (model.Stats, error)
}
