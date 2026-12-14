package repository

import (
	"context"
	"time"
)

// A session retains its ID on rotation. Only the digest of the current
// high-entropy refresh credential is stored. UPDATE serializes concurrent uses.
func (r *UserRepository) StartSession(ctx context.Context, userID, digest string, expires time.Time) (string, error) {
	var id string
	err := r.db.QueryRow(ctx, `INSERT INTO refresh_tokens(user_id,token_hash,expires_at)
  SELECT id,$2,$3 FROM users WHERE id=$1 AND status='active' RETURNING id`, userID, digest, expires).Scan(&id)
	return id, err
}

func (r *UserRepository) RotateSession(ctx context.Context, old, next string, expires time.Time) (string, string, error) {
	var id, user string
	err := r.db.QueryRow(ctx, `UPDATE refresh_tokens t SET token_hash=$2,expires_at=$3
 FROM users u WHERE u.id=t.user_id AND u.status='active' AND t.token_hash=$1
 AND t.revoked_at IS NULL AND t.expires_at>now() RETURNING t.id,t.user_id`, old, next, expires).Scan(&id, &user)
	return id, user, err
}

func (r *UserRepository) RevokeSession(ctx context.Context, digest string) error {
	_, err := r.db.Exec(ctx, "UPDATE refresh_tokens SET revoked_at=now() WHERE token_hash=$1 AND revoked_at IS NULL", digest)
	return err
}

func (r *UserRepository) ActiveSession(ctx context.Context, id, user string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT FROM refresh_tokens t
 JOIN users u ON u.id=t.user_id WHERE t.id=$1 AND t.user_id=$2 AND u.status='active'
 AND t.revoked_at IS NULL AND t.expires_at>now())`, id, user).Scan(&ok)
	return ok, err
}
