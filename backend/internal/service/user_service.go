// Package service holds user business logic.
package service

import (
	"context"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"forgeflow/usermgmt/internal/apperror"
	"forgeflow/usermgmt/internal/model"
	"forgeflow/usermgmt/internal/repository"
)

const maxPageSize = 100

// UserService validates input and orchestrates the repository.
type UserService struct {
	repo            repository.UserRepository
	defaultPageSize int
	now             func() time.Time
}

func NewUserService(repo repository.UserRepository, defaultPageSize int) *UserService {
	if defaultPageSize <= 0 {
		defaultPageSize = 10
	}
	return &UserService{repo: repo, defaultPageSize: defaultPageSize, now: func() time.Time { return time.Now().UTC() }}
}

func normalize(in model.UserInput) (model.UserInput, error) {
	in.FirstName = strings.TrimSpace(in.FirstName)
	in.LastName = strings.TrimSpace(in.LastName)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Phone = strings.TrimSpace(in.Phone)
	in.Department = strings.TrimSpace(in.Department)
	in.Designation = strings.TrimSpace(in.Designation)

	fields := map[string]string{}
	required := map[string]string{
		"firstName": in.FirstName, "lastName": in.LastName, "email": in.Email,
		"department": in.Department, "designation": in.Designation,
	}
	for k, v := range required {
		if v == "" {
			fields[k] = k + " is required"
		} else if utf8.RuneCountInString(v) > 100 {
			fields[k] = k + " must be at most 100 characters"
		}
	}
	if _, bad := fields["email"]; !bad {
		if a, err := mail.ParseAddress(in.Email); err != nil || a.Address != in.Email || !strings.Contains(in.Email[strings.LastIndex(in.Email, "@"):], ".") {
			fields["email"] = "email is invalid"
		}
	}
	if utf8.RuneCountInString(in.Phone) > 20 {
		fields["phone"] = "phone must be at most 20 characters"
	}
	if len(fields) > 0 {
		return in, &apperror.ValidationError{Fields: fields}
	}
	return in, nil
}

func (s *UserService) Create(ctx context.Context, in model.UserInput) (*model.User, error) {
	in, err := normalize(in)
	if err != nil {
		return nil, err
	}
	now := s.now()
	u := &model.User{
		FirstName: in.FirstName, LastName: in.LastName, Email: in.Email, Phone: in.Phone,
		Department: in.Department, Designation: in.Designation,
		Status: model.StatusActive, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *UserService) Get(ctx context.Context, id string) (*model.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *UserService) Update(ctx context.Context, id string, in model.UserInput) (*model.User, error) {
	in, err := normalize(in)
	if err != nil {
		return nil, err
	}
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	u.FirstName, u.LastName, u.Email, u.Phone = in.FirstName, in.LastName, in.Email, in.Phone
	u.Department, u.Designation = in.Department, in.Designation
	u.UpdatedAt = s.now()
	if err := s.repo.Update(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *UserService) SetStatus(ctx context.Context, id, status string) (*model.User, error) {
	if status != model.StatusActive && status != model.StatusInactive {
		return nil, &apperror.ValidationError{Fields: map[string]string{"status": "status must be ACTIVE or INACTIVE"}}
	}
	return s.repo.SetStatus(ctx, id, status, s.now())
}

func (s *UserService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// normalizeFilter validates the status filter and trims and caps the search text.
func normalizeFilter(q model.ListQuery) (model.ListQuery, error) {
	if q.Status != "" && q.Status != model.StatusActive && q.Status != model.StatusInactive {
		return q, &apperror.ValidationError{Fields: map[string]string{"status": "status must be ACTIVE or INACTIVE"}}
	}
	q.Search = strings.TrimSpace(q.Search)
	if utf8.RuneCountInString(q.Search) > 100 {
		q.Search = string([]rune(q.Search)[:100])
	}
	return q, nil
}

// Export streams every user matching the search and status filters; paging is ignored.
func (s *UserService) Export(ctx context.Context, q model.ListQuery, fn func(model.User) error) error {
	q, err := normalizeFilter(q)
	if err != nil {
		return err
	}
	q.Page, q.PageSize = 0, 0
	return s.repo.Export(ctx, q, fn)
}

func (s *UserService) List(ctx context.Context, q model.ListQuery) (*model.ListResult, error) {
	q, err := normalizeFilter(q)
	if err != nil {
		return nil, err
	}
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 {
		q.PageSize = s.defaultPageSize
	}
	if q.PageSize > maxPageSize {
		q.PageSize = maxPageSize
	}
	items, total, err := s.repo.List(ctx, q)
	if err != nil {
		return nil, err
	}
	return &model.ListResult{Items: items, Page: q.Page, PageSize: q.PageSize, Total: total}, nil
}

func (s *UserService) Stats(ctx context.Context) (model.Stats, error) {
	return s.repo.Stats(ctx)
}
