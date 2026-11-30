// Package model contains the domain types.
package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	StatusActive   = "ACTIVE"
	StatusInactive = "INACTIVE"
)

// User is a stored user document.
type User struct {
	ID          bson.ObjectID `json:"id" bson:"_id,omitempty"`
	FirstName   string        `json:"firstName" bson:"firstName"`
	LastName    string        `json:"lastName" bson:"lastName"`
	Email       string        `json:"email" bson:"email"`
	Phone       string        `json:"phone" bson:"phone"`
	Department  string        `json:"department" bson:"department"`
	Designation string        `json:"designation" bson:"designation"`
	Status      string        `json:"status" bson:"status"`
	CreatedAt   time.Time     `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time     `json:"updatedAt" bson:"updatedAt"`
}

// UserInput is the create/update payload.
type UserInput struct {
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Department  string `json:"department"`
	Designation string `json:"designation"`
}

// ListQuery describes a paginated listing request.
type ListQuery struct {
	Search   string
	Status   string
	Page     int
	PageSize int
}

// ListResult is a page of users.
type ListResult struct {
	Items    []User `json:"items"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
	Total    int64  `json:"total"`
}

// Stats holds dashboard counts.
type Stats struct {
	Total    int64 `json:"total"`
	Active   int64 `json:"active"`
	Inactive int64 `json:"inactive"`
}
