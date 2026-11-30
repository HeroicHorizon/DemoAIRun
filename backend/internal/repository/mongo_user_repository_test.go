package repository

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"forgeflow/usermgmt/internal/apperror"
	"forgeflow/usermgmt/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func testRepo(t *testing.T) *MongoUserRepository {
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		t.Skip("MONGODB_URI not set")
	}
	c, err := mongo.Connect(ClientOptions(uri))
	if err != nil {
		t.Fatal(err)
	}
	db := c.Database("usermgmt_test_" + bson.NewObjectID().Hex())
	t.Cleanup(func() { _ = db.Drop(context.Background()); _ = c.Disconnect(context.Background()) })
	r := NewMongoUserRepository(db)
	if err := r.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestMongoCRUDAndUniqueEmail(t *testing.T) {
	r := testRepo(t)
	ctx := context.Background()
	now := time.Now().UTC()
	u := &model.User{FirstName: "A", LastName: "B", Email: "a@b.com", Status: "ACTIVE", CreatedAt: now, UpdatedAt: now}
	if err := r.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	dup := &model.User{Email: "a@b.com"}
	if err := r.Create(ctx, dup); !errors.Is(err, apperror.ErrDuplicateEmail) {
		t.Fatalf("want duplicate, got %v", err)
	}
	got, err := r.GetByID(ctx, u.ID.Hex())
	if err != nil || got.Email != "a@b.com" {
		t.Fatalf("get: %v %v", got, err)
	}
	if _, err := r.SetStatus(ctx, u.ID.Hex(), "INACTIVE", now); err != nil {
		t.Fatal(err)
	}
	s, _ := r.Stats(ctx)
	if s.Total != 1 || s.Inactive != 1 {
		t.Fatalf("stats %+v", s)
	}
	items, total, err := r.List(ctx, model.ListQuery{Search: "A@B", Page: 1, PageSize: 10})
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list %v %d %v", items, total, err)
	}
	if err := r.Delete(ctx, u.ID.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := r.Delete(ctx, u.ID.Hex()); !errors.Is(err, apperror.ErrNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestMongoCancelledContext(t *testing.T) {
	r := testRepo(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.GetByID(ctx, bson.NewObjectID().Hex()); !errors.Is(err, context.Canceled) {
		t.Fatalf("want context canceled, got %v", err)
	}
}
