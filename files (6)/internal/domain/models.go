package domain

import "time"

type User struct {
	ID           string                 `json:"id" db:"id"`
	TeamID       *string                `json:"team_id,omitempty" db:"team_id"`
	Email        string                 `json:"email" db:"email"`
	PasswordHash string                 `json:"-" db:"password_hash"`
	Name         string                 `json:"name,omitempty" db:"name"`
	Role         string                 `json:"role" db:"role"`
	Metadata     map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
	LastLogin    *time.Time             `json:"last_login,omitempty" db:"last_login"`
	CreatedAt    time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at" db:"updated_at"`
}

type Team struct {
	ID        string                 `json:"id" db:"id"`
	Name      string                 `json:"name" db:"name"`
	Slug      string                 `json:"slug" db:"slug"`
	OwnerID   *string                `json:"owner_id,omitempty" db:"owner_id"`
	Metadata  map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
	CreatedAt time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt time.Time              `json:"updated_at" db:"updated_at"`
}

type Pipeline struct {
	ID        string                 `json:"id" db:"id"`
	TeamID    string                 `json:"team_id" db:"team_id"`
	Name      string                 `json:"name" db:"name"`
	IsDefault bool                   `json:"is_default" db:"is_default"`
	Metadata  map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
	CreatedAt time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt time.Time              `json:"updated_at" db:"updated_at"`
}

type PipelineStage struct {
	ID         string                 `json:"id" db:"id"`
	PipelineID string                 `json:"pipeline_id" db:"pipeline_id"`
	Name       string                 `json:"name" db:"name"`
	Position   int                    `json:"position" db:"position"`
	Probability float64               `json:"probability" db:"probability"`
	Metadata   map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
	CreatedAt  time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at" db:"updated_at"`
}

type Lead struct {
	ID         string                 `json:"id" db:"id"`
	TeamID     string                 `json:"team_id" db:"team_id"`
	PipelineID *string                `json:"pipeline_id,omitempty" db:"pipeline_id"`
	StageID    *string                `json:"stage_id,omitempty" db:"stage_id"`
	OwnerID    *string                `json:"owner_id,omitempty" db:"owner_id"`
	Name       string                 `json:"name" db:"name"`
	Company    string                 `json:"company,omitempty" db:"company"`
	Email      string                 `json:"email,omitempty" db:"email"`
	Phone      string                 `json:"phone,omitempty" db:"phone"`
	Source     string                 `json:"source,omitempty" db:"source"`
	Status     string                 `json:"status" db:"status"`
	Value      *float64               `json:"value,omitempty" db:"value"`
	Currency   *string                `json:"currency,omitempty" db:"currency"`
	Metadata   map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
	CreatedAt  time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at" db:"updated_at"`
	ClosedAt   *time.Time             `json:"closed_at,omitempty" db:"closed_at"`
	LostReason *string                `json:"lost_reason,omitempty" db:"lost_reason"`
}

type LeadActivity struct {
	ID          string                 `json:"id" db:"id"`
	LeadID      string                 `json:"lead_id" db:"lead_id"`
	UserID      *string                `json:"user_id,omitempty" db:"user_id"`
	Type        string                 `json:"type" db:"type"`
	Subject     string                 `json:"subject,omitempty" db:"subject"`
	Body        string                 `json:"body,omitempty" db:"body"`
	Metadata    map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
	ScheduledAt *time.Time             `json:"scheduled_at,omitempty" db:"scheduled_at"`
	CompletedAt *time.Time             `json:"completed_at,omitempty" db:"completed_at"`
	CreatedAt   time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at" db:"updated_at"`
}

type Followup struct {
	ID         string                 `json:"id" db:"id"`
	LeadID     string                 `json:"lead_id" db:"lead_id"`
	UserID     *string                `json:"user_id,omitempty" db:"user_id"`
	ActivityID *string                `json:"activity_id,omitempty" db:"activity_id"`
	DueAt      time.Time              `json:"due_at" db:"due_at"`
	Recurrence *string                `json:"recurrence,omitempty" db:"recurrence"`
	Timezone   string                 `json:"timezone" db:"timezone"`
	Status     string                 `json:"status" db:"status"`
	LastRunAt  *time.Time             `json:"last_run_at,omitempty" db:"last_run_at"`
	NextRunAt  *time.Time             `json:"next_run_at,omitempty" db:"next_run_at"`
	Metadata   map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
	CreatedAt  time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at" db:"updated_at"`
}

type LeadScore struct {
	ID           string                 `json:"id" db:"id"`
	LeadID       string                 `json:"lead_id" db:"lead_id"`
	Score        int                    `json:"score" db:"score"`
	Factors      map[string]interface{} `json:"factors" db:"factors"`
	CalculatedAt time.Time              `json:"calculated_at" db:"calculated_at"`
	CreatedAt    time.Time              `json:"created_at" db:"created_at"`
}

type Note struct {
	ID         string                 `json:"id" db:"id"`
	LeadID     string                 `json:"lead_id" db:"lead_id"`
	UserID     *string                `json:"user_id,omitempty" db:"user_id"`
	Body       string                 `json:"body" db:"body"`
	Attachments []map[string]interface{} `json:"attachments,omitempty" db:"attachments"`
	CreatedAt  time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at" db:"updated_at"`
}

type Webhook struct {
	ID          string                 `json:"id" db:"id"`
	Name        string                 `json:"name" db:"name"`
	URL         string                 `json:"url" db:"url"`
	Secret      *string                `json:"secret,omitempty" db:"secret"`
	TeamID      *string                `json:"team_id,omitempty" db:"team_id"`
	EventTypes  []string               `json:"event_types" db:"event_types"`
	LastStatus  *string                `json:"last_status,omitempty" db:"last_status"`
	LastAttempt *string                `json:"last_attempt_at,omitempty" db:"last_attempt_at"`
	Disabled    bool                   `json:"disabled" db:"disabled"`
	CreatedAt   time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at" db:"updated_at"`
}

type Notification struct {
	ID        string                 `json:"id" db:"id"`
	UserID    string                 `json:"user_id" db:"user_id"`
	LeadID    *string                `json:"lead_id,omitempty" db:"lead_id"`
	Type      string                 `json:"type" db:"type"`
	Payload   map[string]interface{} `json:"payload" db:"payload"`
	Read      bool                   `json:"read" db:"read"`
	CreatedAt time.Time              `json:"created_at" db:"created_at"`
}