package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/emisell/emisell-snapshot/internal/model"
)

type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

func (r *UserRepo) GetByAPIKey(ctx context.Context, apiKey string) (*model.User, error) {
	var u model.User
	err := r.pool.QueryRow(ctx,
		`SELECT id, email, api_key, plan, quota_limit, quota_used, quota_reset_at, is_active, created_at, updated_at
		 FROM users WHERE api_key = $1 AND is_active = true`, apiKey).
		Scan(&u.ID, &u.Email, &u.APIKey, &u.Plan, &u.QuotaLimit, &u.QuotaUsed, &u.QuotaResetAt, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) Create(ctx context.Context, email string) (*model.User, error) {
	apiKey, err := generateAPIKey()
	if err != nil {
		return nil, err
	}

	var u model.User
	err = r.pool.QueryRow(ctx,
		`INSERT INTO users (email, api_key) VALUES ($1, $2)
		 RETURNING id, email, api_key, plan, quota_limit, quota_used, quota_reset_at, is_active, created_at, updated_at`,
		email, apiKey).
		Scan(&u.ID, &u.Email, &u.APIKey, &u.Plan, &u.QuotaLimit, &u.QuotaUsed, &u.QuotaResetAt, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) IncrementUsage(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET quota_used = quota_used + 1, updated_at = NOW() WHERE id = $1`, userID)
	return err
}

func (r *UserRepo) CheckQuota(ctx context.Context, userID string) (bool, error) {
	var quotaLimit, quotaUsed int
	err := r.pool.QueryRow(ctx,
		`SELECT quota_limit, quota_used FROM users WHERE id = $1`, userID).
		Scan(&quotaLimit, &quotaUsed)
	if err != nil {
		return false, err
	}
	return quotaUsed < quotaLimit, nil
}

func generateAPIKey() (string, error) {
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return "es_" + hex.EncodeToString(bytes), nil
}
