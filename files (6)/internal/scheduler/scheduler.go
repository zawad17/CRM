package scheduler

import (
	"context"
	"time"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"

	"example.com/crm/internal/repository"
)

type Scheduler struct {
	cron   *cron.Cron
	repos  repository.Repositories
	logger *zap.Logger
}

func NewScheduler(repos repository.Repositories, logger *zap.Logger) *Scheduler {
	c := cron.New(cron.WithChain())
	s := &Scheduler{
		cron:   c,
		repos:  repos,
		logger: logger,
	}
	// register jobs
	s.cron.AddFunc("@every 1m", s.runFollowups)
	s.cron.AddFunc("@every 5m", s.runScoring)
	return s
}

func (s *Scheduler) Start() {
	s.logger.Info("starting scheduler")
	s.cron.Start()
}

func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
	}
	s.logger.Info("stopped scheduler")
}

// runFollowups finds due followups and triggers handlers
func (s *Scheduler) runFollowups() {
	ctx := context.Background()
	s.logger.Debug("scheduler: runFollowups start")
	// list due followups
	// TODO: use paginated listing and process
	if err := s.repos.FollowupRepo.UpdateStatus(ctx, "dummy", "pending"); err != nil {
		s.logger.Error("followup processing error", zap.Error(err))
	}
	s.logger.Debug("scheduler: runFollowups end")
}

// runScoring recalculates scores for leads needing update
func (s *Scheduler) runScoring() {
	ctx := context.Background()
	s.logger.Debug("scheduler: runScoring start")
	// TODO: call scoring service or repo batch
	s.logger.Debug("scheduler: runScoring end")
}