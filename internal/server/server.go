package server

import (
	"context"
	"log"
	"sync"
	"time"

	gomasterv1 "github.com/greyskp/gomaster/gen/gomaster/v1"
	"github.com/greyskp/gomaster/internal/cloudsync"
	"github.com/greyskp/gomaster/internal/domain"
	"github.com/greyskp/gomaster/internal/storage"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// matchData holds the current state of a match.
type matchData struct {
	match *domain.Match
}

// GomasterServer handles match state management, event persistence, and cloud synchronization.
type GomasterServer struct {
	gomasterv1.UnimplementedGomasterServer
	mu      sync.Mutex
	matches map[string]*matchData
	store   *storage.EventStore
	syncer  *cloudsync.FirestoreSync
}

// NewGomasterServer creates and returns a new GomasterServer instance with an initialized matches map and the provided event store.
func NewGomasterServer(store *storage.EventStore) *GomasterServer {
	return &GomasterServer{
		matches: make(map[string]*matchData),
		store:   store,
	}
}

// IngestShot processes an incoming shot event, persists it to storage, and updates the match state.
func (s *GomasterServer) IngestShot(ctx context.Context, req *gomasterv1.ShotEvent) (*gomasterv1.IngestAck, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	matchID := req.MatchId

	if _, exists := s.matches[matchID]; !exists {
		s.matches[matchID] = &matchData{
			match: domain.NewMatch(matchID),
		}
	}

	inserted, err := s.store.SaveEvent(ctx, req)
	if err != nil {
		return &gomasterv1.IngestAck{
			Accepted: false,
			Message:  "failed to persist event",
		}, err
	}

	if !inserted {
		return &gomasterv1.IngestAck{
			Accepted: true,
			Message:  "duplicate event ignored",
		}, nil
	}

	s.matches[matchID].match.ApplyShot(req)

	return &gomasterv1.IngestAck{
		Accepted: true,
		Message:  "event processed",
	}, nil
}

// GetMatchStats retrieves the current state of a match by its ID, updating the timestamp to the current time.
func (s *GomasterServer) GetMatchStats(ctx context.Context, req *gomasterv1.MatchRequest) (*gomasterv1.MatchState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	match, exists := s.matches[req.MatchId]
	if !exists {
		return domain.NewMatch(req.MatchId).State, nil
	}

	match.match.State.UpdatedAt = timestamppb.New(time.Now())

	return match.match.State, nil
}

// ReplayAll reconstructs all match states from persisted events in storage.
func (s *GomasterServer) ReplayAll(ctx context.Context) error {
	matchIDs, err := s.store.LoadMatchIDs(ctx)
	if err != nil {
		return err
	}

	for _, matchID := range matchIDs {
		events, err := s.store.LoadEvents(ctx, matchID)
		if err != nil {
			return err
		}

		m := domain.NewMatch(matchID)

		for _, e := range events {
			m.ApplyShot(e)
		}

		s.matches[matchID] = &matchData{match: m}
	}

	return nil
}

// SetSyncer sets the Firestore syncer for the server.
func (s *GomasterServer) SetSyncer(syncer *cloudsync.FirestoreSync) {
	s.syncer = syncer
}

// StartBackgroundSync periodically syncs all match states to the cloud every 5 seconds until context cancellation.
func (s *GomasterServer) StartBackgroundSync(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Safely copy matches under lock
			s.mu.Lock()
			matches := make([]*domain.Match, 0, len(s.matches))
			for _, m := range s.matches {
				matches = append(matches, m.match)
			}
			s.mu.Unlock()

			// Sync each match to the cloud
			for _, m := range matches {
				if s.syncer != nil {
					err := s.syncer.SyncMatch(ctx, m.State)
					if err != nil {
						log.Println("sync error:", err)
					}
				}
			}
		case <-ctx.Done():
			return
		}
	}
}
