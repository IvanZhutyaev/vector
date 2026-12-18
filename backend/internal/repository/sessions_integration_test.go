//go:build integration

package repository

import (
	"crypto/rand"
	"errors"
	"testing"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/testdb"
	"github.com/jackc/pgx/v5"
)

func TestAccountSuspension(t *testing.T) {
	db := testdb.Open(t)
	ctx := t.Context()
	uid, _ := testdb.Company(t, db)
	users, admin := NewUserRepository(db), NewAdminRepository(db)
	create := func(digest string) string {
		return testdb.ID(t, db, `INSERT INTO refresh_tokens(user_id,token_hash,expires_at)
 VALUES($1,$2,now()+interval '1 hour') RETURNING id`, uid, digest)
	}
	digest := rand.Text()
	sid := create(digest)
	check := func(id string, want bool) {
		t.Helper()
		if active, err := users.ActiveSession(ctx, id, uid); err != nil || active != want {
			t.Fatalf("active=%v want=%v err=%v", active, want, err)
		}
	}
	stale := &model.User{ID: uid, Status: model.StatusActive, FirstName: "Test"}
	if err := users.UpdateProfile(ctx, stale); err != nil {
		t.Fatal(err)
	}
	check(sid, true)
	if err := admin.SetUserStatus(ctx, uid, "blocked"); err != nil {
		t.Fatal(err)
	}
	if err := users.UpdateProfile(ctx, stale); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("stale profile update: %v", err)
	}
	check(sid, false)
	var revoked bool
	if err := db.QueryRow(ctx, "SELECT revoked_at IS NOT NULL FROM refresh_tokens WHERE id=$1", sid).Scan(&revoked); err != nil || !revoked {
		t.Fatal("not revoked on block", err)
	}
	legacy := create(rand.Text())
	if err := admin.SetUserStatus(ctx, uid, model.StatusActive); err != nil {
		t.Fatal(err)
	}
	check(sid, false)
	check(legacy, false)
	if _, _, err := users.RotateSession(ctx, digest, rand.Text(), time.Now().Add(time.Hour)); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("old session rotated: %v", err)
	}
	check(create(rand.Text()), true)
}
