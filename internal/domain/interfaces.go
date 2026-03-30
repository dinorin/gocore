package domain

import (
	"context"
	"time"
)

type PersistenceProvider interface {
	GetDB() interface{}
	Close() error
}

type CacheProvider interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Delete(ctx context.Context, key string) error
	Close() error
}

// User Model
type User struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
}

// UserRepository - Interface for DB operations
type UserRepository interface {
	Create(ctx context.Context, email string) (*User, error)
	List(ctx context.Context) ([]User, error)
}

type OAuth2Provider interface {
	GetAuthURL(state string) string
	ExchangeCode(ctx context.Context, code string) (string, error)
}

type AuthManager interface {
	GenerateToken(userID string) (string, error)
	ValidateToken(tokenStr string) (interface{}, error)
}
