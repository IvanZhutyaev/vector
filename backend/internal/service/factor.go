package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

var ErrFactor = errors.New("Введите новый код из приложения или резервный код.")
var ErrFactorLimit = errors.New("Слишком много попыток. Повторите через пять минут.")
var ErrFactorSetup = errors.New("Проверьте пароль и состояние защиты. Для настройки запросите новый ключ.")

type factor struct {
	Secret   []byte
	Recovery string
	Pending  string
	Expired  bool
	Last     int64
	Locked   bool
}

func loadFactor(ctx context.Context, tx pgx.Tx, id string) (*factor, error) {
	var f factor
	err := tx.QueryRow(ctx, `SELECT secret,recovery_hash,coalesce(pending_session::text,''),
 coalesce(expires_at<=now(),false),last_step,coalesce(retry_at>now(),false)
 FROM account_factors WHERE user_id=$1`, id).Scan(&f.Secret, &f.Recovery, &f.Pending, &f.Expired, &f.Last, &f.Locked)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &f, err
}

// RFC 6238, the six-digit SHA-1 profile supported by authenticator apps.
func totp(secret []byte, step int64) string {
	mac := hmac.New(sha1.New, secret)
	mac.Write(binary.BigEndian.AppendUint64(nil, uint64(step)))
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 15
	value := binary.BigEndian.Uint32(sum[offset:]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1000000)
}

func (s *AuthService) factorCipher() (cipher.AEAD, error) {
	if len(s.factorKey) == 0 {
		return nil, errors.New("persistent MFA key required")
	}
	mac := hmac.New(sha256.New, s.factorKey)
	mac.Write([]byte("vector/account-factor/v1"))
	block, err := aes.NewCipher(mac.Sum(nil))
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func logFactor(ctx context.Context, tx pgx.Tx, id, event string) error {
	_, err := tx.Exec(ctx, "INSERT INTO activity_log(account_id,event) VALUES($1,$2)", id, event)
	return err
}

// Return rejection separately from database errors so failed attempts commit.
func (s *AuthService) consumeCode(ctx context.Context, tx pgx.Tx, id string, f *factor, code string, disable bool) (error, error) {
	if f.Locked {
		return ErrFactorLimit, nil
	}
	if code == "" {
		return ErrFactor, nil
	}
	recovery := f.Pending == "" && hmac.Equal([]byte(f.Recovery), []byte(hashToken(code)))
	step := int64(-1)
	if !recovery {
		aead, err := s.factorCipher()
		if err != nil {
			return nil, err
		}
		secret, err := aead.Open(nil, nil, f.Secret, []byte(id))
		if err != nil {
			return nil, err
		}
		now := time.Now().Unix() / 30
		for i := now - 1; i <= now+1; i++ {
			if i > f.Last && hmac.Equal([]byte(totp(secret, i)), []byte(code)) {
				step = i
			}
		}
	}
	if !recovery && step < 0 {
		_, err := tx.Exec(ctx, `UPDATE account_factors SET attempts=(attempts+1)%5,
    retry_at=CASE WHEN attempts=4 THEN now()+interval '5 minutes' END WHERE user_id=$1`, id)
		if err != nil {
			return nil, err
		}
		return ErrFactor, logFactor(ctx, tx, id, "factor.rejected")
	}
	event := "factor.verified"
	if recovery || disable {
		if _, err := tx.Exec(ctx, "DELETE FROM account_factors WHERE user_id=$1", id); err != nil {
			return nil, err
		}
		event = "factor.disabled"
		if recovery {
			event = "factor.recovered"
			if _, err := tx.Exec(ctx, "UPDATE refresh_tokens SET revoked_at=now() WHERE user_id=$1 AND revoked_at IS NULL", id); err != nil {
				return nil, err
			}
		}
	} else {
		if f.Pending != "" {
			event = "factor.enabled"
		}
		if _, err := tx.Exec(ctx, `UPDATE account_factors SET last_step=$2,attempts=0,retry_at=NULL,
    pending_session=NULL,expires_at=NULL WHERE user_id=$1`, id, step); err != nil {
			return nil, err
		}
	}
	return nil, logFactor(ctx, tx, id, event)
}

type FactorSetup struct {
	Secret   string `json:"secret,omitempty"`
	Recovery string `json:"recovery,omitempty"`
	Enabled  bool   `json:"enabled"`
}

func (s *AuthService) ChangeFactor(ctx context.Context, id, sid, action, password, code string) (FactorSetup, error) {
	var result FactorSetup
	var rejected error
	if action == "setup" || action == "disable" {
		user, err := s.userRepo.GetByID(ctx, id)
		if err != nil {
			return result, err
		}
		if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
			return result, ErrFactorSetup
		}
	}
	err := s.userRepo.WithAccount(ctx, id, func(tx pgx.Tx) error {
		var valid bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM refresh_tokens WHERE id=$1 AND user_id=$2 AND revoked_at IS NULL AND expires_at>now())`, sid, id).Scan(&valid); err != nil {
			return err
		}
		if !valid {
			return ErrFactorSetup
		}
		f, err := loadFactor(ctx, tx, id)
		if err != nil {
			return err
		}
		enabled := f != nil && f.Pending == ""
		switch action {
		case "setup":
			if enabled {
				return ErrFactorSetup
			}
			var secret [20]byte
			rand.Read(secret[:])
			result.Secret = base32.StdEncoding.EncodeToString(secret[:])
			result.Recovery = rand.Text()
			aead, err := s.factorCipher()
			if err != nil {
				return err
			}
			sealed := aead.Seal(nil, nil, secret[:], []byte(id))
			_, err = tx.Exec(ctx, `INSERT INTO account_factors(user_id,secret,recovery_hash,pending_session,expires_at)
     VALUES($1,$2,$3,$4,now()+interval '10 minutes')
     ON CONFLICT(user_id) DO UPDATE SET secret=excluded.secret,recovery_hash=excluded.recovery_hash,
       pending_session=excluded.pending_session,expires_at=excluded.expires_at`, id, sealed, hashToken(result.Recovery), sid)
			return err
		case "confirm":
			if f == nil || f.Pending != sid || f.Expired || code == "" {
				return ErrFactorSetup
			}
			result.Enabled = true
		case "disable":
			if !enabled || len(code) != 6 {
				return ErrFactorSetup
			}
		default:
			return ErrFactorSetup
		}
		rejected, err = s.consumeCode(ctx, tx, id, f, code, action == "disable")
		if err != nil || rejected != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE refresh_tokens SET revoked_at=now() WHERE user_id=$1 AND id<>$2 AND revoked_at IS NULL", id, sid)
		return err
	})
	if err != nil {
		return FactorSetup{}, err
	}
	return result, rejected
}
