package repository

import (
	"context"
	"errors"
	"net"
	"regexp"
	"time"

	"forgeflow/usermgmt/internal/apperror"
	"forgeflow/usermgmt/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// MongoUserRepository implements UserRepository on MongoDB.
type MongoUserRepository struct {
	coll *mongo.Collection
}

// NewMongoUserRepository wraps the users collection.
func NewMongoUserRepository(db *mongo.Database) *MongoUserRepository {
	return &MongoUserRepository{coll: db.Collection("users")}
}

// EnsureIndexes creates the unique email index.
func (r *MongoUserRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.coll.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true).SetName("uniq_email"),
	})
	return mapErr(err)
}

// buildFilter creates a structured BSON filter; search text is regex-escaped.
func buildFilter(q model.ListQuery) bson.D {
	filter := bson.D{}
	if q.Status != "" {
		filter = append(filter, bson.E{Key: "status", Value: q.Status})
	}
	if q.Search != "" {
		re := bson.Regex{Pattern: regexp.QuoteMeta(q.Search), Options: "i"}
		filter = append(filter, bson.E{Key: "$or", Value: bson.A{
			bson.D{{Key: "firstName", Value: re}},
			bson.D{{Key: "lastName", Value: re}},
			bson.D{{Key: "email", Value: re}},
		}})
	}
	return filter
}

func oid(id string) (bson.ObjectID, error) {
	o, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return o, apperror.ErrInvalidID
	}
	return o, nil
}

// mapErr translates driver errors into application errors without leaking details.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	if errors.Is(err, mongo.ErrNoDocuments) {
		return apperror.ErrNotFound
	}
	if mongo.IsDuplicateKeyError(err) {
		return apperror.ErrDuplicateEmail
	}
	var ne net.Error
	if mongo.IsTimeout(err) || mongo.IsNetworkError(err) || errors.As(err, &ne) {
		return apperror.ErrUnavailable
	}
	var se mongo.ServerError
	if !errors.As(err, &se) {
		// server selection and other client-side connectivity failures
		return apperror.ErrUnavailable
	}
	return err
}

func (r *MongoUserRepository) Create(ctx context.Context, u *model.User) error {
	u.ID = bson.NewObjectID()
	_, err := r.coll.InsertOne(ctx, u)
	return mapErr(err)
}

func (r *MongoUserRepository) GetByID(ctx context.Context, id string) (*model.User, error) {
	o, err := oid(id)
	if err != nil {
		return nil, err
	}
	var u model.User
	if err := r.coll.FindOne(ctx, bson.D{{Key: "_id", Value: o}}).Decode(&u); err != nil {
		return nil, mapErr(err)
	}
	return &u, nil
}

func (r *MongoUserRepository) List(ctx context.Context, q model.ListQuery) ([]model.User, int64, error) {
	filter := buildFilter(q)
	total, err := r.coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, mapErr(err)
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "createdAt", Value: -1}, {Key: "_id", Value: -1}}).
		SetSkip(int64((q.Page - 1) * q.PageSize)).
		SetLimit(int64(q.PageSize))
	cur, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, mapErr(err)
	}
	items := []model.User{}
	if err := cur.All(ctx, &items); err != nil {
		return nil, 0, mapErr(err)
	}
	return items, total, nil
}

func (r *MongoUserRepository) Update(ctx context.Context, u *model.User) error {
	set := bson.D{
		{Key: "firstName", Value: u.FirstName}, {Key: "lastName", Value: u.LastName},
		{Key: "email", Value: u.Email}, {Key: "phone", Value: u.Phone},
		{Key: "department", Value: u.Department}, {Key: "designation", Value: u.Designation},
		{Key: "updatedAt", Value: u.UpdatedAt},
	}
	res := r.coll.FindOneAndUpdate(ctx, bson.D{{Key: "_id", Value: u.ID}},
		bson.D{{Key: "$set", Value: set}}, options.FindOneAndUpdate().SetReturnDocument(options.After))
	var out model.User
	if err := res.Decode(&out); err != nil {
		return mapErr(err)
	}
	*u = out
	return nil
}

func (r *MongoUserRepository) SetStatus(ctx context.Context, id, status string, updatedAt time.Time) (*model.User, error) {
	o, err := oid(id)
	if err != nil {
		return nil, err
	}
	res := r.coll.FindOneAndUpdate(ctx, bson.D{{Key: "_id", Value: o}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: status}, {Key: "updatedAt", Value: updatedAt}}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After))
	var u model.User
	if err := res.Decode(&u); err != nil {
		return nil, mapErr(err)
	}
	return &u, nil
}

func (r *MongoUserRepository) Delete(ctx context.Context, id string) error {
	o, err := oid(id)
	if err != nil {
		return err
	}
	res, err := r.coll.DeleteOne(ctx, bson.D{{Key: "_id", Value: o}})
	if err != nil {
		return mapErr(err)
	}
	if res.DeletedCount == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

func (r *MongoUserRepository) Stats(ctx context.Context) (model.Stats, error) {
	var s model.Stats
	var err error
	if s.Total, err = r.coll.CountDocuments(ctx, bson.D{}); err != nil {
		return s, mapErr(err)
	}
	if s.Active, err = r.coll.CountDocuments(ctx, bson.D{{Key: "status", Value: model.StatusActive}}); err != nil {
		return s, mapErr(err)
	}
	s.Inactive = s.Total - s.Active
	return s, nil
}

// ClientOptions builds driver options for a connection string.
func ClientOptions(uri string) *options.ClientOptions {
	return options.Client().ApplyURI(uri).SetServerSelectionTimeout(5 * time.Second)
}

// Export streams all matching users, newest first, without paging.
func (r *MongoUserRepository) Export(ctx context.Context, q model.ListQuery, fn func(model.User) error) error {
	opts := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}, {Key: "_id", Value: -1}})
	cur, err := r.coll.Find(ctx, buildFilter(q), opts)
	if err != nil {
		return mapErr(err)
	}
	defer cur.Close(ctx)
	for cur.Next(ctx) {
		var u model.User
		if err := cur.Decode(&u); err != nil {
			return mapErr(err)
		}
		if err := fn(u); err != nil {
			return err
		}
	}
	return mapErr(cur.Err())
}
