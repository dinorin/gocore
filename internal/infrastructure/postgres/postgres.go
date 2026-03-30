package postgres

import (
	"database/sql"
	"fmt"
	"os"
	_ "github.com/lib/pq"
	"gocore/internal/domain"
)

type PostgresProvider struct {
	db *sql.DB
}

func NewPostgresProvider(connString string) (domain.PersistenceProvider, error) {
	db, err := sql.Open("postgres", connString)
	if err != nil {
		return nil, err
	}
	
	if err := db.Ping(); err != nil {
		return nil, err
	}
	
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(25)
	p := &PostgresProvider{db: db}
	
	// Auto-Migrate for Trial (In production, use golang-migrate or similar)
	if err := p.Migrate(); err != nil {
		fmt.Printf("Migration warning: %v\n", err)
	}
	
	return p, nil
}

func (p *PostgresProvider) Migrate() error {
	// Simple auto-migration for testing
	schema, err := os.ReadFile("migrations/001_create_users.up.sql")
	if err != nil {
		return err
	}
	_, err = p.db.Exec(string(schema))
	return err
}

func (p *PostgresProvider) GetDB() interface{} {
	return p.db
}

func (p *PostgresProvider) Close() error {
	return p.db.Close()
}