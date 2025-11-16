package service

import "context"

// Service interfaces define business logic boundaries.

type UserService interface {
	CreateUser(ctx context.Context, payload interface{}) (interface{}, error)
	GetUser(ctx context.Context, id string) (interface{}, error)
	UpdateUser(ctx context.Context, id string, patch map[string]interface{}) error
	DeleteUser(ctx context.Context, id string) error
}

type LeadService interface {
	CreateLead(ctx context.Context, payload interface{}) (interface{}, error)
	GetLead(ctx context.Context, id string) (interface{}, error)
	UpdateLead(ctx context.Context, id string, patch map[string]interface{}) error
	ListLeads(ctx context.Context, filters map[string]interface{}) ([]interface{}, int64, error)
}

type ActivityService interface {
	CreateActivity(ctx context.Context, payload interface{}) (interface{}, error)
	ListActivities(ctx context.Context, leadID string) ([]interface{}, error)
	CompleteActivity(ctx context.Context, id string) error
}

type FollowupService interface {
	ScheduleFollowup(ctx context.Context, payload interface{}) (interface{}, error)
	RunDueFollowups(ctx context.Context) error
}

type ScoringService interface {
	CalculateLeadScore(ctx context.Context, leadID string) (int, error)
	RecalculateBatch(ctx context.Context) error
}

type WebhookService interface {
	DispatchEvent(ctx context.Context, eventType string, payload interface{}) error
	Receive(ctx context.Context, rawPayload []byte, headers map[string]string) error
}