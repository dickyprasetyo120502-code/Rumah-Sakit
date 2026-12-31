package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Claims represents custom JWT claims for access and refresh tokens.
type Claims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// Service implements authentication business logic.
type Service struct {
	repo          *Repository
	jwtSecret     string
	refreshSecret string
}

// NewService creates a new auth Service.
func NewService(repo *Repository, jwtSecret, refreshSecret string) *Service {
	return &Service{
		repo:          repo,
		jwtSecret:     jwtSecret,
		refreshSecret: refreshSecret,
	}
}

// Login verifies email and password, returning access and refresh tokens.
func (s *Service) Login(req LoginRequest) (*TokenResponse, error) {
	if s.repo.db == nil {
		return nil, errors.New("database is not connected")
	}

	u, err := s.repo.FindUserByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid email or password")
		}
		return nil, err
	}

	if !u.IsActive {
		return nil, errors.New("account is inactive")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid email or password")
	}

	return s.generateTokenPair(u.ID, u.Email, u.Name, u.Role.Name)
}

// Refresh validates a refresh token and issues a new token pair.
func (s *Service) Refresh(refreshToken string) (*TokenResponse, error) {
	if s.repo.db == nil {
		return nil, errors.New("database is not connected")
	}

	token, err := jwt.ParseWithClaims(refreshToken, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.refreshSecret), nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid or expired refresh token")
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	u, err := s.repo.FindUserByID(claims.UserID)
	if err != nil || !u.IsActive {
		return nil, errors.New("user not found or inactive")
	}

	return s.generateTokenPair(u.ID, u.Email, u.Name, u.Role.Name)
}

func (s *Service) generateTokenPair(userID uint, email, name, role string) (*TokenResponse, error) {
	now := time.Now()

	accessClaims := Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, err
	}

	refreshClaims := Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString([]byte(s.refreshSecret))
	if err != nil {
		return nil, err
	}

	return &TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User: UserInfo{
			ID:    userID,
			Name:  name,
			Email: email,
			Role:  role,
		},
	}, nil
}
