package repository

import (
	"testing"

	"forgeflow/usermgmt/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestSearchFilterEscapesRegex(t *testing.T) {
	f := buildFilter(model.ListQuery{Search: ".*(a+)"})
	or := f[0].Value.(bson.A)
	re := or[0].(bson.D)[0].Value.(bson.Regex)
	if re.Pattern != `\.\*\(a\+\)` || re.Options != "i" {
		t.Fatalf("pattern not escaped: %q", re.Pattern)
	}
	if len(or) != 3 {
		t.Fatalf("want 3 search fields, got %d", len(or))
	}
}

func TestStatusFilter(t *testing.T) {
	f := buildFilter(model.ListQuery{Status: model.StatusActive})
	if len(f) != 1 || f[0].Key != "status" || f[0].Value != "ACTIVE" {
		t.Fatalf("bad filter: %v", f)
	}
	if len(buildFilter(model.ListQuery{})) != 0 {
		t.Fatal("empty query should give empty filter")
	}
}
