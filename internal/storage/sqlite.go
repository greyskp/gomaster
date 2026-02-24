package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	_ "modernc.org/sqlite"

	gomasterv1 "github.com/greyskp/gomaster/gen/gomaster/v1"
)

type EventStore struct {
	db *sql.DB
}

// NewEventStore creates and initializes a new SQLite-backed EventStore with the events table schema.
func NewEventStore(path string) (*EventStore, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		event_id TEXT NOT NULL,
		match_id TEXT NOT NULL,
		payload TEXT NOT NULL,
		UNIQUE(event_id)
	);
	`

	_, err = db.Exec(schema)
	if err != nil {
		return nil, err
	}

	return &EventStore{db: db}, nil
}

// SaveEvent persists a shot event to the database and returns false if a UNIQUE constraint violation occurs.
func (s *EventStore) SaveEvent(ctx context.Context, event *gomasterv1.ShotEvent) (bool, error) {
	data, err := json.Marshal(event)
	if err != nil {
		return false, err
	}

	_, err = s.db.ExecContext(ctx,
		`INSERT INTO events (event_id, match_id, payload) VALUES (?, ?, ?)`,
		event.EventId,
		event.MatchId,
		string(data),
	)

	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return false, err
		}
	}

	return true, nil
}

// LoadEvents retrieves all shot events for a given match from the database, ordered by creation time.
func (s *EventStore) LoadEvents(ctx context.Context, matchID string) ([]*gomasterv1.ShotEvent, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT payload FROM events WHERE match_id = ? ORDER BY id ASC`,
		matchID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*gomasterv1.ShotEvent

	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}

		var event gomasterv1.ShotEvent
		if err := json.Unmarshal([]byte(payload), &event); err != nil {
			return nil, err
		}

		events = append(events, &event)
	}

	return events, nil
}

// LoadMatchIDs retrieves all distinct match IDs from the events table.
func (s *EventStore) LoadMatchIDs(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT match_id FROM events`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}

	return ids, nil
}
