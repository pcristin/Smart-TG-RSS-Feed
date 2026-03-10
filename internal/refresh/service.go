package refresh

import (
	"context"
	"fmt"
	"time"
)

type CacheStore interface {
	LastRefresh(ctx context.Context) (time.Time, error)
	SetLastRefresh(ctx context.Context, ts time.Time) error
}

type SyncFn func(ctx context.Context) error

type Result struct {
	Refreshed   bool
	LastRefresh time.Time
}

type Service struct {
	ttl    time.Duration
	store  CacheStore
	syncFn SyncFn
	nowFn  func() time.Time
	group  Group
}

func NewService(ttl time.Duration, store CacheStore, syncFn SyncFn) *Service {
	return &Service{
		ttl:    ttl,
		store:  store,
		syncFn: syncFn,
		nowFn:  time.Now,
	}
}

func (s *Service) EnsureFresh(ctx context.Context) (Result, error) {
	last, err := s.store.LastRefresh(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("load last refresh: %w", err)
	}
	if s.isFresh(last) {
		return Result{Refreshed: false, LastRefresh: last}, nil
	}

	v, err := s.group.Do("refresh", func() (any, error) {
		latest, err := s.store.LastRefresh(ctx)
		if err != nil {
			return Result{}, fmt.Errorf("load last refresh in flight: %w", err)
		}
		if s.isFresh(latest) {
			return Result{Refreshed: false, LastRefresh: latest}, nil
		}

		if err := s.syncFn(ctx); err != nil {
			return Result{}, fmt.Errorf("sync: %w", err)
		}
		now := s.nowFn().UTC()
		if err := s.store.SetLastRefresh(ctx, now); err != nil {
			return Result{}, fmt.Errorf("set last refresh: %w", err)
		}
		return Result{Refreshed: true, LastRefresh: now}, nil
	})
	if err != nil {
		return Result{}, err
	}

	result, ok := v.(Result)
	if !ok {
		return Result{}, fmt.Errorf("unexpected refresh result type %T", v)
	}
	return result, nil
}

func (s *Service) isFresh(last time.Time) bool {
	if last.IsZero() {
		return false
	}
	return s.nowFn().Sub(last) < s.ttl
}
