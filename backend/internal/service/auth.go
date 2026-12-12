package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo       *repository.UserRepository
	notifications  *NotificationService
	jwtSecret      []byte
	accessTTL      time.Duration
	refreshTTL     time.Duration
}

type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func NewAuthService(userRepo *repository.UserRepository, notifications *NotificationService, jwtSecret string, accessTTL, refreshTTL time.Duration) *AuthService {
	return &AuthService{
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

	tokens, err := s.issueTokens(ctx, u.ID)
	if err != nil {
		return nil, nil, err
	}
	return u, tokens, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*model.User, *Tokens, error) {
	u, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, nil, errors.New("invalid credentials")
	}
	if u.PasswordHash == "" {
		return nil, nil, errors.New("password not set for this account")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, nil, errors.New("invalid credentials")
	}

	tokens, err := s.issueTokens(ctx, u.ID)
	if err != nil {
		return nil, nil, err
	}
	return u, tokens, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*Tokens, error) {
	claims, err := s.parseToken(refreshToken)
	if err != nil {
		return nil, err
	}

	userID := claims["sub"].(string)
	tokenHash := hashToken(refreshToken)

	// Проверяем, что refresh-токен существует и не отозван
	// Используем прямой запрос к БД через репозиторий — здесь упрощённо через userRepo
	// (в продакшене вынести в отдельный репозиторий refresh-токенов)
	_ = tokenHash
	_ = userID

	// Для MVP: выпускаем новую пару, старый токен не отзываем здесь (можно доработать)
	return s.issueTokens(ctx, userID)
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	_ = ctx
	_ = refreshToken
	// В MVP отзыв реализуется через БД; здесь заглушка для сигнатуры
	return nil
}

func (s *AuthService) GetMe(ctx context.Context, userID string) (*model.User, error) {
	return s.userRepo.GetByID(ctx, userID)
}

func (s *AuthService) issueTokens(ctx context.Context, userID string) (*Tokens, error) {
	accessToken, err := s.createToken(userID, s.accessTTL)
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.createToken(userID, s.refreshTTL)
	if err != nil {
		return nil, err
	}
	return &Tokens{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

func (s *AuthService) createToken(userID string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub": userID,
		"iat": now.Unix(),
		"exp": now.Add(ttl).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func (s *AuthService) parseToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("invalid token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}
	return claims, nil
}

func hashToken(token string) string {
	_ = slog.Default()
	return token // упрощение для MVP
}

var ErrUserAlreadyExists = errors.New("email already registered")
var ErrInvalidRole = errors.New("role must be customer or executor")