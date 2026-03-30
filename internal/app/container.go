package app

import (
	"context"
	"sync"
	"database/sql"
	"go.uber.org/zap"
	"gocore/config"
	"gocore/internal/domain"
	"gocore/internal/infrastructure/postgres"
	"gocore/internal/infrastructure/redis"
	"gocore/internal/infrastructure/external"
)

type Registry struct {
	mu           sync.RWMutex
	dbOnce       sync.Once
	redisOnce    sync.Once
	googleOnce   sync.Once
	jwtOnce      sync.Once
	repoOnce     sync.Once
	
	db          domain.PersistenceProvider
	userRepo    domain.UserRepository
	cache       domain.CacheProvider
	google      domain.OAuth2Provider
	auth        domain.AuthManager
	cfg         *config.Config
	Logger      *zap.Logger
}

func NewRegistry(cfg *config.Config, logger *zap.Logger) *Registry {
	return &Registry{cfg: cfg, Logger: logger}
}

func (r *Registry) GetDB() domain.PersistenceProvider {
	r.dbOnce.Do(func() {
		if r.cfg.DBURL == "" { r.Logger.Fatal("DB_URL missing") }
		db, err := postgres.NewPostgresProvider(r.cfg.DBURL)
		if err != nil { r.Logger.Fatal("DB failed", zap.Error(err)) }
		r.db = db
	})
	return r.db
}

// GetUserRepo - Lazy loads DB connection THEN initializes Repo
func (r *Registry) GetUserRepo() domain.UserRepository {
	r.repoOnce.Do(func() {
		// First ensure DB is connected (triggers Lazy DB Load)
		dbProv := r.GetDB()
		rawDB := dbProv.GetDB().(*sql.DB)
		r.userRepo = postgres.NewUserRepository(rawDB)
	})
	return r.userRepo
}

func (r *Registry) GetCache() domain.CacheProvider {
	r.redisOnce.Do(func() {
		if r.cfg.RedisURL == "" { return }
		cache, err := redis.NewRedisProvider(r.cfg.RedisURL)
		if err != nil { return }
		r.cache = cache
	})
	return r.cache
}

func (r *Registry) GetGoogleAuth() domain.OAuth2Provider {
	r.googleOnce.Do(func() {
		if r.cfg.GoogleClientID == "" { r.Logger.Fatal("GOOGLE missing") }
		r.google = external.NewGoogleOAuth(r.cfg.GoogleClientID, r.cfg.GoogleClientSecret, r.cfg.GoogleRedirectURL)
	})
	return r.google
}

func (r *Registry) GetAuth() domain.AuthManager {
	r.jwtOnce.Do(func() {
		if r.cfg.JWTSecret == "" { r.Logger.Fatal("JWT missing") }
		r.auth = NewJWTAuth(r.cfg.JWTSecret)
	})
	return r.auth
}

func (r *Registry) Shutdown(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.db != nil { r.db.Close() }
	if r.cache != nil { r.cache.Close() }
	return nil
}