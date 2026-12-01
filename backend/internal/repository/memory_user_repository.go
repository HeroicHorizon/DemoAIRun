package repository

import (
	"context"
	"sort"
	"strings"
	"time"

	"forgeflow/usermgmt/internal/apperror"
	"forgeflow/usermgmt/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// MemoryUserRepository is an in-memory UserRepository for service and handler tests.
type MemoryUserRepository struct {
	Users   map[string]*model.User
	LastCtx context.Context
	LastQ   model.ListQuery
}

var _ UserRepository = (*MemoryUserRepository)(nil)

func NewMemoryUserRepository() *MemoryUserRepository {
	return &MemoryUserRepository{Users: map[string]*model.User{}}
}

func (f *MemoryUserRepository) emailTaken(email string, except bson.ObjectID) bool {
	for _, u := range f.Users {
		if u.Email == email && u.ID != except {
			return true
		}
	}
	return false
}
func (f *MemoryUserRepository) Create(ctx context.Context, u *model.User) error {
	f.LastCtx = ctx
	if f.emailTaken(u.Email, bson.NilObjectID) {
		return apperror.ErrDuplicateEmail
	}
	u.ID = bson.NewObjectID()
	c := *u
	f.Users[u.ID.Hex()] = &c
	return nil
}
func (f *MemoryUserRepository) GetByID(ctx context.Context, id string) (*model.User, error) {
	f.LastCtx = ctx
	if _, err := bson.ObjectIDFromHex(id); err != nil {
		return nil, apperror.ErrInvalidID
	}
	u, ok := f.Users[id]
	if !ok {
		return nil, apperror.ErrNotFound
	}
	c := *u
	return &c, nil
}
func (f *MemoryUserRepository) List(ctx context.Context, q model.ListQuery) ([]model.User, int64, error) {
	f.LastCtx, f.LastQ = ctx, q
	var all []model.User
	for _, u := range f.Users {
		if q.Status != "" && u.Status != q.Status {
			continue
		}
		s := strings.ToLower(q.Search)
		if s != "" && !strings.Contains(strings.ToLower(u.FirstName+"|"+u.LastName+"|"+u.Email), s) {
			continue
		}
		all = append(all, *u)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Email < all[j].Email })
	total := int64(len(all))
	start := (q.Page - 1) * q.PageSize
	if start > len(all) {
		start = len(all)
	}
	end := start + q.PageSize
	if end > len(all) {
		end = len(all)
	}
	return append([]model.User{}, all[start:end]...), total, nil
}
func (f *MemoryUserRepository) Update(ctx context.Context, u *model.User) error {
	f.LastCtx = ctx
	if f.emailTaken(u.Email, u.ID) {
		return apperror.ErrDuplicateEmail
	}
	c := *u
	f.Users[u.ID.Hex()] = &c
	return nil
}
func (f *MemoryUserRepository) SetStatus(ctx context.Context, id, status string, at time.Time) (*model.User, error) {
	u, err := f.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	u.Status, u.UpdatedAt = status, at
	f.Users[id] = u
	return u, nil
}
func (f *MemoryUserRepository) Delete(ctx context.Context, id string) error {
	if _, err := f.GetByID(ctx, id); err != nil {
		return err
	}
	delete(f.Users, id)
	return nil
}
func (f *MemoryUserRepository) Stats(ctx context.Context) (model.Stats, error) {
	var s model.Stats
	for _, u := range f.Users {
		s.Total++
		if u.Status == model.StatusActive {
			s.Active++
		} else {
			s.Inactive++
		}
	}
	return s, nil
}

func (f *MemoryUserRepository) Export(ctx context.Context, q model.ListQuery, fn func(model.User) error) error {
	f.LastCtx, f.LastQ = ctx, q
	var all []model.User
	for _, u := range f.Users {
		if q.Status != "" && u.Status != q.Status {
			continue
		}
		s := strings.ToLower(q.Search)
		if s != "" && !strings.Contains(strings.ToLower(u.FirstName+"|"+u.LastName+"|"+u.Email), s) {
			continue
		}
		all = append(all, *u)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Email < all[j].Email })
	for _, u := range all {
		if err := fn(u); err != nil {
			return err
		}
	}
	return nil
}
