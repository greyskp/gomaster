package cloudsync

import (
	"context"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/option"

	gomasterv1 "github.com/greyskp/gomaster/gen/gomaster/v1"
)

type FirestoreSync struct {
	client *firestore.Client
}

// NewFirestoreSync creates and returns a new FirestoreSync instance with an initialized client.
func NewFirestoreSync(ctx context.Context) (*FirestoreSync, error) {
	client, err := firestore.NewClient(
		ctx,
		"zenniz-gomaster",
		option.WithoutAuthentication(),
	)
	if err != nil {
		return nil, err
	}

	return &FirestoreSync{client: client}, nil
}

// SyncMatch pushes the latest aggregated match state (score, stats, sets) to Firestore for external cloud persistence.
func (f *FirestoreSync) SyncMatch(ctx context.Context, state *gomasterv1.MatchState) error {
	// Build completed sets
	sets := make([]map[string]any, 0, len(state.CompletedSets))
	for _, s := range state.CompletedSets {
		sets = append(sets, map[string]any{
			"a": int64(s.GamesA),
			"b": int64(s.GamesB),
		})
	}

	doc := map[string]any{
		"finished": state.Finished,
		"winner":   state.Winner.String(),

		"sets": sets,

		"player_a": map[string]any{
			"aces":                     int64(state.PlayerA.Aces),
			"double_faults":            int64(state.PlayerA.DoubleFaults),
			"winners":                  int64(state.PlayerA.Winners),
			"errors":                   int64(state.PlayerA.Errors),
			"fastest_serve":            state.PlayerA.FastestServe,
			"first_serve_attempts":     int64(state.PlayerA.TotalFirstServes),
			"first_serves_in":          int64(state.PlayerA.FirstServesIn),
			"break_points_opportunity": int64(state.PlayerA.TotalBreakPoints),
			"break_points_converted":   int64(state.PlayerA.BreakPointsConverted),
		},

		"player_b": map[string]any{
			"aces":                     int64(state.PlayerB.Aces),
			"double_faults":            int64(state.PlayerB.DoubleFaults),
			"winners":                  int64(state.PlayerB.Winners),
			"errors":                   int64(state.PlayerB.Errors),
			"fastest_serve":            state.PlayerB.FastestServe,
			"first_serve_attempts":     int64(state.PlayerB.TotalFirstServes),
			"first_serves_in":          int64(state.PlayerB.FirstServesIn),
			"break_points_opportunity": int64(state.PlayerB.TotalBreakPoints),
			"break_points_converted":   int64(state.PlayerB.BreakPointsConverted),
		},
	}

	_, err := f.client.Collection("matches").
		Doc(state.Id).
		Set(ctx, doc)

	return err
}
