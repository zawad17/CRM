package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type Repositories struct {
	UserRepo     UserRepository
	TeamRepo     TeamRepository
	LeadRepo     LeadRepository
	ActivityRepo ActivityRepository
	FollowupRepo FollowupRepository
	ScoreRepo    ScoreRepository
	WebhookRepo  WebhookRepository
	NoteRepo     NoteRepository
	NotifRepo    NotificationRepository
	DBPool       *pgxpool.Pool
	Logger       *zap.Logger
}

func NewRepositories(pool *pgxpool.Pool, logger *zap.Logger) Repositories {
	// instantiate concrete repo implementations (sqlc) here
	return Repositories{
		DBPool: pool,
		Logger: logger,
	}
}

type UserRepository interface {
	Create(ctx context.Context, u interface{}) error
	GetByID(ctx context.Context, id string) (interface{}, error)
	GetByEmail(ctx context.Context, email string) (interface{}, error)
	Update(ctx context.Context, id string, patch map[string]interface{}) error
	Delete(ctx context.Context, id string) error
}

type TeamRepository interface {
	Create(ctx context.Context, t interface{}) error
	GetByID(ctx context.Context, id string) (interface{}, error)
	Update(ctx context.Context, id string, patch map[string]interface{}) error
	Delete(ctx context.Context, id string) error
}

type LeadRepository interface {
	Create(ctx context.Context, l interface{}) (string, error)
	GetByID(ctx context.Context, id string) (interface{}, error)
	Update(ctx context.Context, id string, patch map[string]interface{}) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filters map[string]interface{}) ([]interface{}, int64, error)
	Search(ctx context.Context, q string, opts map[string]interface{}) ([]interface{}, int64, error)
}

type ActivityRepository interface {
	Create(ctx context.Context, a interface{}) (string, error)
	ListByLead(ctx context.Context, leadID string) ([]interface{}, error)
	Update(ctx context.Context, id string, patch map[string]interface{}) error
}

type FollowupRepository interface {
	Create(ctx context.Context, f interface{}) (string, error)
	ListDue(ctx context.Context, atCursor string, limit int) ([]interface{}, error)
	UpdateStatus(ctx context.Context, id string, status string) error
}

type ScoreRepository interface {
	Upsert(ctx context.Context, s interface{}) error
	GetByLead(ctx context.Context, leadID string) (interface{}, error)
}

type WebhookRepository interface {
	Create(ctx context.Context, w interface{}) (string, error)
	ListByEvent(ctx context.Context, eventType string) ([]interface{}, error)
	MarkAttempt(ctx context.Context, id string, status string, resp interface{}) error
}

type NoteRepository interface {
	Create(ctx context.Context, n interface{}) (string, error)
	ListByLead(ctx context.Context, leadID string) ([]interface{}, error)
}

type NotificationRepository interface {
	Create(ctx context.Context, n interface{}) (string, error)
	ListByUser(ctx context.Context, userID string, unreadOnly bool) ([]interface{}, error)
	MarkRead(ctx context.Context, id string) error
}