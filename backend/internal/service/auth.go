package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	factorKey     []byte
	userRepo      *repository.UserRepository
	notifications *NotificationService
	jwtSecret     []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
}

type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func NewAuthService(userRepo *repository.UserRepository, notifications *NotificationService, jwtSecret, factorKey string, accessTTL, refreshTTL time.Duration) *AuthService {
	return &AuthService{
		factorKey:     []byte(factorKey),
		userRepo:      userRepo,
		notifications: notifications,
		jwtSecret:     []byte(jwtSecret),
		accessTTL:     accessTTL,
		refreshTTL:    refreshTTL,
	}
}

func (s *AuthService) Register(ctx context.Context, email, password, firstName, lastName, role string) (*model.User, *Tokens, error) {
	role = strings.ToLower(strings.TrimSpace(role))
	if role == "" {
		role = model.RoleCustomer
	}
	if role != model.RoleCustomer && role != model.RoleExecutor {
		return nil, nil, ErrInvalidRole
	}
	exists, err := s.userRepo.ExistsByEmail(ctx, email)
	if err != nil {
		return nil, nil, err
	}
	if exists {
		return nil, nil, ErrUserAlreadyExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, err
	}

	u := &model.User{
		Email:        email,
		PasswordHash: string(hash),
		FirstName:    firstName,
		LastName:     lastName,
		Role:         role,
		Status:       model.StatusActive,
	}
	if err := s.userRepo.Create(ctx, u); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, nil, ErrUserAlreadyExists
		}
		return nil, nil, err
	}

	s.notifications.NotifyAdminsBestEffort(ctx, "admin",
		"Новый пользователь",
		fmt.Sprintf("Зарегистрирован %s: %s %s (%s).", role, firstName, lastName, email),
		"/admin")

	tokens, err := s.issueTokens(ctx, u.ID, "")
	if err != nil {
		return nil, nil, err
	}
	return u, tokens, nil
}

func (s *AuthService) Login(ctx context.Context, email, password, code string) (*model.User, *Tokens, error) {
	u, err := s.userRepo.GetByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, nil, err
	}
	if u.PasswordHash == "" || u.Status != model.StatusActive {
		return nil, nil, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, nil, ErrInvalidCredentials
	}

	tokens, err := s.issueTokens(ctx, u.ID, code)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, nil, err
	}
	return u, tokens, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*Tokens, error) {
	next := rand.Text()
	sid, uid, err := s.userRepo.RotateSession(ctx, hashToken(refreshToken), hashToken(next), time.Now().Add(s.refreshTTL))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvalidRefresh
	}
	if err != nil {
		return nil, err
	}
	return s.signSession(sid, uid, next)
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	return s.userRepo.RevokeSession(ctx, hashToken(refreshToken))
}

func (s *AuthService) GetMe(ctx context.Context, userID string) (*model.User, error) {
	return s.userRepo.GetByID(ctx, userID)
}

func (s *AuthService) issueTokens(ctx context.Context, userID, code string) (*Tokens, error) {
	refresh := rand.Text()
	var sid string
	var rejected error
	err := s.userRepo.WithAccount(ctx, userID, func(tx pgx.Tx) error {
		factor, err := loadFactor(ctx, tx, userID)
		if err != nil {
			return err
		}
		if factor != nil && factor.Pending == "" {
			rejected, err = s.consumeCode(ctx, tx, userID, factor, code, false)
			if err != nil || rejected != nil {
				return err
			}
		}
		return tx.QueryRow(ctx, `INSERT INTO refresh_tokens(user_id,token_hash,expires_at)
    VALUES($1,$2,$3) RETURNING id`, userID, hashToken(refresh), time.Now().Add(s.refreshTTL)).Scan(&sid)
	})
	if err != nil {
		return nil, err
	}
	if rejected != nil {
		return nil, rejected
	}
	return s.signSession(sid, userID, refresh)
}

func (s *AuthService) signSession(sid, userID, refresh string) (*Tokens, error) {
	now := time.Now()
	claims := jwt.MapClaims{"sub": userID, "sid": sid, "jti": rand.Text(), "iat": now.Unix(), "exp": now.Add(s.accessTTL).Unix()}
	access, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
	if err != nil {
		return nil, err
	}
	return &Tokens{AccessToken: access, RefreshToken: refresh}, nil
}

func hashToken(token string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(token))) }

var ErrUserAlreadyExists = errors.New("email already registered")
var ErrInvalidRole = errors.New("role must be customer or executor")

var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrInvalidRefresh = errors.New("invalid refresh token")
