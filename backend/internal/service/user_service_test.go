package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"forgeflow/usermgmt/internal/apperror"
	"forgeflow/usermgmt/internal/model"
	"forgeflow/usermgmt/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func valid(email string) model.UserInput {
	return model.UserInput{FirstName: "John", LastName: "Doe", Email: email, Phone: "+911234567890", Department: "Eng", Designation: "SE"}
}

func TestCreate_Valid(t *testing.T) {
	s := NewUserService(repository.NewMemoryUserRepository(), 10)
	u, err := s.Create(context.Background(), valid("  John.Doe@Example.com "))
	if err != nil {
		t.Fatal(err)
	}
	if u.Email != "john.doe@example.com" || u.Status != model.StatusActive || u.CreatedAt.IsZero() || u.ID.IsZero() {
		t.Fatalf("unexpected user %+v", u)
	}
}

func TestCreate_MissingFields(t *testing.T) {
	f := repository.NewMemoryUserRepository()
	_, err := NewUserService(f, 10).Create(context.Background(), model.UserInput{})
	var ve *apperror.ValidationError
	if !errors.As(err, &ve) || len(ve.Fields) != 5 || len(f.Users) != 0 {
		t.Fatalf("err=%v users=%d", err, len(f.Users))
	}
}

func TestCreate_InvalidEmail(t *testing.T) {
	for _, e := range []string{"nope", "a@b", "a b@c.com", "Joe <a@b.com>"} {
		if _, err := NewUserService(repository.NewMemoryUserRepository(), 10).Create(context.Background(), valid(e)); !errors.Is(err, apperror.ErrValidation) {
			t.Fatalf("%q: want validation error, got %v", e, err)
		}
	}
}

func TestCreate_DuplicateEmail(t *testing.T) {
	s := NewUserService(repository.NewMemoryUserRepository(), 10)
	_, _ = s.Create(context.Background(), valid("a@b.com"))
	if _, err := s.Create(context.Background(), valid("A@B.com")); !errors.Is(err, apperror.ErrDuplicateEmail) {
		t.Fatalf("got %v", err)
	}
}

func TestGet_MalformedID(t *testing.T) {
	if _, err := NewUserService(repository.NewMemoryUserRepository(), 10).Get(context.Background(), "xyz"); !errors.Is(err, apperror.ErrInvalidID) {
		t.Fatal(err)
	}
}

func TestGet_NotFound(t *testing.T) {
	if _, err := NewUserService(repository.NewMemoryUserRepository(), 10).Get(context.Background(), bson.NewObjectID().Hex()); !errors.Is(err, apperror.ErrNotFound) {
		t.Fatal(err)
	}
}

func TestUpdate_RefreshesUpdatedAt(t *testing.T) {
	s := NewUserService(repository.NewMemoryUserRepository(), 10)
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return t0 }
	u, _ := s.Create(context.Background(), valid("a@b.com"))
	s.now = func() time.Time { return t0.Add(time.Hour) }
	in := valid("a@b.com")
	in.FirstName = "Jane"
	got, err := s.Update(context.Background(), u.ID.Hex(), in)
	if err != nil || got.FirstName != "Jane" || !got.UpdatedAt.After(got.CreatedAt) {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestUpdate_DuplicateEmail(t *testing.T) {
	s := NewUserService(repository.NewMemoryUserRepository(), 10)
	_, _ = s.Create(context.Background(), valid("a@b.com"))
	u2, _ := s.Create(context.Background(), valid("c@d.com"))
	if _, err := s.Update(context.Background(), u2.ID.Hex(), valid("a@b.com")); !errors.Is(err, apperror.ErrDuplicateEmail) {
		t.Fatal(err)
	}
}

func TestSetStatus_ActiveInactive(t *testing.T) {
	s := NewUserService(repository.NewMemoryUserRepository(), 10)
	u, _ := s.Create(context.Background(), valid("a@b.com"))
	got, err := s.SetStatus(context.Background(), u.ID.Hex(), model.StatusInactive)
	if err != nil || got.Status != model.StatusInactive {
		t.Fatal(got, err)
	}
	got, err = s.SetStatus(context.Background(), u.ID.Hex(), model.StatusActive)
	if err != nil || got.Status != model.StatusActive {
		t.Fatal(got, err)
	}
}

func TestSetStatus_Invalid(t *testing.T) {
	s := NewUserService(repository.NewMemoryUserRepository(), 10)
	u, _ := s.Create(context.Background(), valid("a@b.com"))
	if _, err := s.SetStatus(context.Background(), u.ID.Hex(), "BANNED"); !errors.Is(err, apperror.ErrValidation) {
		t.Fatal(err)
	}
}

func TestDelete_NotFound(t *testing.T) {
	if err := NewUserService(repository.NewMemoryUserRepository(), 10).Delete(context.Background(), bson.NewObjectID().Hex()); !errors.Is(err, apperror.ErrNotFound) {
		t.Fatal(err)
	}
}

func TestList_PaginationClamp(t *testing.T) {
	f := repository.NewMemoryUserRepository()
	s := NewUserService(f, 10)
	if _, err := s.List(context.Background(), model.ListQuery{Page: -3, PageSize: 5000}); err != nil {
		t.Fatal(err)
	}
	if f.LastQ.Page != 1 || f.LastQ.PageSize != 100 {
		t.Fatalf("%+v", f.LastQ)
	}
	_, _ = s.List(context.Background(), model.ListQuery{})
	if f.LastQ.PageSize != 10 {
		t.Fatalf("default page size: %+v", f.LastQ)
	}
	if _, err := s.List(context.Background(), model.ListQuery{Status: "X"}); !errors.Is(err, apperror.ErrValidation) {
		t.Fatal(err)
	}
}

func TestStats(t *testing.T) {
	s := NewUserService(repository.NewMemoryUserRepository(), 10)
	a, _ := s.Create(context.Background(), valid("a@b.com"))
	_, _ = s.Create(context.Background(), valid("c@d.com"))
	_, _ = s.SetStatus(context.Background(), a.ID.Hex(), model.StatusInactive)
	st, _ := s.Stats(context.Background())
	if st.Total != 2 || st.Active != 1 || st.Inactive != 1 {
		t.Fatalf("%+v", st)
	}
}

type ctxKey struct{}

func TestContextPropagated(t *testing.T) {
	f := repository.NewMemoryUserRepository()
	ctx := context.WithValue(context.Background(), ctxKey{}, "v")
	_, _ = NewUserService(f, 10).List(ctx, model.ListQuery{})
	if f.LastCtx.Value(ctxKey{}) != "v" {
		t.Fatal("context not propagated to repository")
	}
}

func TestExportValidatesStatusAndTrimsSearch(t *testing.T) {
	f := repository.NewMemoryUserRepository()
	s := NewUserService(f, 10)
	if err := s.Export(context.Background(), model.ListQuery{Search: "  bob  ", Status: "ACTIVE", Page: 3, PageSize: 5}, func(model.User) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if f.LastQ.Search != "bob" || f.LastQ.Page != 0 || f.LastQ.PageSize != 0 {
		t.Fatalf("%+v", f.LastQ)
	}
	if err := s.Export(context.Background(), model.ListQuery{Status: "X"}, nil); !errors.Is(err, apperror.ErrValidation) {
		t.Fatal(err)
	}
}
