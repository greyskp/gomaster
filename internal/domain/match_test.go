package domain

import (
	"testing"

	gomasterv1 "github.com/greyskp/gomaster/gen/gomaster/v1"
)

func TestSimplePointWin(t *testing.T) {
	// Create a new match
	m := NewMatch("match-1")

	// Player A hits the ball out
	shot := &gomasterv1.ShotEvent{
		Side:    gomasterv1.Side_SIDE_A,
		IsIn:    false,
		IsServe: false,
	}

	// Apply the shot
	m.ApplyShot(shot)

	// Verify Player B wins the point
	if m.State.Score.PointB != 1 {
		t.Fatalf("expected Player B to have 1 point, got %d", m.State.Score.PointB)
	}
}

func TestGameWin(t *testing.T) {
	// Create a new match
	m := NewMatch("match-1")

	// Player B hits the ball out 4 times (Player A wins 4 points)
	for i := 0; i < 4; i++ {
		shot := &gomasterv1.ShotEvent{
			Side: gomasterv1.Side_SIDE_B,
			IsIn: false,
		}
		m.ApplyShot(shot)
	}

	// Verify Player A wins the game
	if m.State.Score.GameA != 1 {
		t.Fatalf("expected Player A to win 1 game, got %d", m.State.Score.GameA)
	}

	// Verify points reset after game
	if m.State.Score.PointA != 0 || m.State.Score.PointB != 0 {
		t.Fatalf("points should reset after game")
	}
}

func TestSetWin(t *testing.T) {
	m := NewMatch("match-1")

	// Player A wins 6 games (Player B hits out 4 times per game)
	for g := 0; g < 6; g++ {
		for range 4 {
			shot := &gomasterv1.ShotEvent{
				Side: gomasterv1.Side_SIDE_B,
				IsIn: false,
			}
			m.ApplyShot(shot)
		}
	}

	// Verify Player A wins the set
	if m.State.Score.SetA != 1 {
		t.Fatalf("expected Player A to win 1 set, got %d", m.State.Score.SetA)
	}
}

func TestDoubleFault(t *testing.T) {
	// Create a new match
	m := NewMatch("match-1")

	// Player A's first serve goes out
	m.ApplyShot(&gomasterv1.ShotEvent{
		Side:    gomasterv1.Side_SIDE_A,
		IsServe: true,
		IsIn:    false,
	})

	// Player A's second serve goes out (double fault)
	m.ApplyShot(&gomasterv1.ShotEvent{
		Side:    gomasterv1.Side_SIDE_A,
		IsServe: true,
		IsIn:    false,
	})

	// Verify double fault is recorded
	if m.State.PlayerA.DoubleFaults != 1 {
		t.Fatalf("expected 1 double fault, got %d", m.State.PlayerA.DoubleFaults)
	}

	// Verify Player B wins the point
	if m.State.Score.PointB != 1 {
		t.Fatalf("expected Player B to win point on double fault")
	}
}

func TestReplayDeterminism(t *testing.T) {
	// Define a sequence of shot events
	events := []*gomasterv1.ShotEvent{
		{Side: gomasterv1.Side_SIDE_A, IsIn: false},
		{Side: gomasterv1.Side_SIDE_B, IsIn: false},
		{Side: gomasterv1.Side_SIDE_A, IsIn: false},
	}

	// Create first match and apply all events
	m1 := NewMatch("match-1")
	for _, e := range events {
		m1.ApplyShot(e)
	}

	// Create second match and apply same events
	m2 := NewMatch("match-1")
	for _, e := range events {
		m2.ApplyShot(e)
	}

	// Verify both matches have identical final state
	if m1.State.Score.PointA != m2.State.Score.PointA ||
		m1.State.Score.PointB != m2.State.Score.PointB {
		t.Fatalf("replay should produce identical state")
	}
}

func TestMatchEnd(t *testing.T) {
	// Create a new match
	m := NewMatch("match-1")

	// Set match state to 6/0 - 5/0, 40-0 (Player A is about to win)
	m.State.Score.SetA = 1
	m.State.Score.GameA = 5
	m.State.Score.PointA = 3

	// Player B puts the ball out (match-ending point)
	m.ApplyShot(&gomasterv1.ShotEvent{
		Side:    gomasterv1.Side_SIDE_B,
		IsServe: false,
		IsIn:    false,
	})

	// Verify match is finished and Player A is the winner
	if m.State.Finished == false || m.State.Winner != gomasterv1.Side_SIDE_A {
		t.Fatalf("Error with ending the match")
	}

	// Save current state
	prevSetA := m.State.Score.SetA
	prevGameA := m.State.Score.GameA
	prevPointA := m.State.Score.PointA

	// Try to apply another shot after match is finished
	m.ApplyShot(&gomasterv1.ShotEvent{
		Side: gomasterv1.Side_SIDE_A,
		IsIn: false,
	})

	// Verify state does not change after match is finished
	if m.State.Score.SetA != prevSetA ||
		m.State.Score.GameA != prevGameA ||
		m.State.Score.PointA != prevPointA {
		t.Fatalf("state changed after match was finished")
	}
}

func TestTieBreak(t *testing.T) {
	// Create a new match
	m := NewMatch("match-1")

	// Set score to 6-6 games (tie-break condition)
	m.State.Score.GameA = 6
	m.State.Score.GameB = 6
	m.State.IsTieBreak = true

	// Player A wins 7 points in the tie-break
	for range 7 {
		m.ApplyShot(&gomasterv1.ShotEvent{
			Side:    gomasterv1.Side_SIDE_A,
			IsServe: false,
			IsIn:    true,
		})
		m.ApplyShot(&gomasterv1.ShotEvent{
			Side:    gomasterv1.Side_SIDE_B,
			IsServe: false,
			IsIn:    false,
		})
	}

	// Verify Player A wins the set via tie-break
	if m.State.Score.SetA != 1 {
		t.Fatalf("expected Player A to win set via tie-break")
	}

	// Verify tie-break flag is reset
	if m.State.IsTieBreak {
		t.Fatalf("tie-break should be reset")
	}
}

func TestAces(t *testing.T) {
	// Create a new match
	m := NewMatch("match-1")

	// Both players serve 7 aces (serve that opponent can't reach)
	for range 7 {
		m.ApplyShot(&gomasterv1.ShotEvent{
			Side:                 gomasterv1.Side_SIDE_A,
			IsServe:              true,
			IsIn:                 true,
			SecondBounceDetected: true,
		})
		m.ApplyShot(&gomasterv1.ShotEvent{
			Side:                 gomasterv1.Side_SIDE_B,
			IsServe:              true,
			IsIn:                 true,
			SecondBounceDetected: true,
		})
	}

	// Verify Player A has 7 aces recorded
	if m.State.PlayerA.Aces != 7 {
		t.Fatalf("expected Player A to have 7 aces registered")
	}

	// Verify Player B has 7 aces recorded
	if m.State.PlayerB.Aces != 7 {
		t.Fatalf("expected Player B to have 7 aces registered")
	}
}

func TestBreakPointOpportunity_NoConversion(t *testing.T) {
	// Create a new match
	m := NewMatch("match-1")

	// Set score to 30–40 (A serving, B has break point)
	m.State.Score.PointA = 2
	m.State.Score.PointB = 3
	m.State.CurrentServer = gomasterv1.Side_SIDE_A

	// Player A wins the point (saves break)
	m.applyPoint(gomasterv1.Side_SIDE_A)

	// Verify B had a break point opportunity
	if m.State.PlayerB.TotalBreakPoints != 1 {
		t.Fatalf("expected 1 break point opportunity for B, got %d",
			m.State.PlayerB.TotalBreakPoints)
	}

	// Verify B did not convert the break point
	if m.State.PlayerB.BreakPointsConverted != 0 {
		t.Fatalf("expected 0 break points converted for B")
	}
}

func TestBreakPointConverted(t *testing.T) {
	// Create a new match
	m := NewMatch("match-1")

	// Set score to 30–40 (A serving, B has break point)
	m.State.Score.PointA = 2
	m.State.Score.PointB = 3
	m.State.CurrentServer = gomasterv1.Side_SIDE_A

	// Player B wins the break point
	m.applyPoint(gomasterv1.Side_SIDE_B)

	// Verify B had a break point opportunity
	if m.State.PlayerB.TotalBreakPoints != 1 {
		t.Fatalf("expected 1 break point opportunity for B")
	}

	// Verify B converted the break point
	if m.State.PlayerB.BreakPointsConverted != 1 {
		t.Fatalf("expected 1 break point converted for B")
	}

	// Verify B wins the game after converting break point
	if m.State.Score.GameB != 1 {
		t.Fatalf("expected B to win game")
	}
}

func TestMultipleBreakPointsSameGame(t *testing.T) {
	// Create a new match
	m := NewMatch("match-1")

	// Player A is serving
	m.State.CurrentServer = gomasterv1.Side_SIDE_A

	// Set score to 30–40 (B has first break point)
	m.State.Score.PointA = 2
	m.State.Score.PointB = 3

	// Player A saves break point → 40–40
	m.applyPoint(gomasterv1.Side_SIDE_A)

	// Set score to 40–Ad B (B has second break point)
	m.State.Score.PointA = 3
	m.State.Score.PointB = 4

	// Player B wins the game
	m.applyPoint(gomasterv1.Side_SIDE_B)

	// Verify B had 2 break point opportunities in the same game
	if m.State.PlayerB.TotalBreakPoints != 2 {
		t.Fatalf("expected 2 break point opportunities, got %d",
			m.State.PlayerB.TotalBreakPoints)
	}

	// Verify B converted only 1 of the 2 break points
	if m.State.PlayerB.BreakPointsConverted != 1 {
		t.Fatalf("expected 1 break point converted")
	}
}

func TestNoBreakPointsInTieBreak(t *testing.T) {
	// Create a new match in a tie-break
	m := NewMatch("match-1")

	// Simulate tie-break state
	m.State.IsTieBreak = true
	m.State.CurrentServer = gomasterv1.Side_SIDE_A

	// Player B wins a point in the tie-break
	m.applyPoint(gomasterv1.Side_SIDE_B)

	// Verify no break points are counted during tie-break
	if m.State.PlayerA.TotalBreakPoints != 0 ||
		m.State.PlayerB.TotalBreakPoints != 0 {
		t.Fatalf("break points should not be counted in tie-break")
	}
}

func TestServerAlternatesAfterGame(t *testing.T) {
	// Create a new match
	m := NewMatch("match-1")

	// Verify initial server is Player A
	if m.State.CurrentServer != gomasterv1.Side_SIDE_A {
		t.Fatalf("expected initial server to be A")
	}

	// Give Player A a game (4 straight points)
	m.applyPoint(gomasterv1.Side_SIDE_A)
	m.applyPoint(gomasterv1.Side_SIDE_A)
	m.applyPoint(gomasterv1.Side_SIDE_A)
	m.applyPoint(gomasterv1.Side_SIDE_A)

	// Verify server switches to Player B after A wins game
	if m.State.CurrentServer != gomasterv1.Side_SIDE_B {
		t.Fatalf("expected server to switch to B after A wins game")
	}

	// Give Player B a game (4 straight points)
	m.applyPoint(gomasterv1.Side_SIDE_B)
	m.applyPoint(gomasterv1.Side_SIDE_B)
	m.applyPoint(gomasterv1.Side_SIDE_B)
	m.applyPoint(gomasterv1.Side_SIDE_B)

	// Verify server switches back to Player A after B wins game
	if m.State.CurrentServer != gomasterv1.Side_SIDE_A {
		t.Fatalf("expected server to switch back to A after B wins game")
	}
}

func TestApplyShot_RallyWinner(t *testing.T) {
	// Create a new match
	m := NewMatch("test-match")

	// Player A hits a winner
	shot := &gomasterv1.ShotEvent{
		MatchId:              "test-match",
		Side:                 gomasterv1.Side_SIDE_A,
		IsServe:              false,
		IsIn:                 true,
		SecondBounceDetected: true,
	}

	m.ApplyShot(shot)

	// Verify that Player A for the point
	if m.State.Score.PointA != 1 {
		t.Fatalf("expected PointA = 1, got %d", m.State.Score.PointA)
	}

	// Verify that a winner is registered for Player A
	if m.State.PlayerA.Winners != 1 {
		t.Fatalf("expected PlayerA Winners = 1, got %d", m.State.PlayerA.Winners)
	}
}

func TestTieBreakServerSwitching(t *testing.T) {
	// Create a new match
	m := NewMatch("test")

	// Force 6-6 situation
	m.State.Score.GameA = 6
	m.State.Score.GameB = 6
	m.State.IsTieBreak = true
	m.State.CurrentServer = gomasterv1.Side_SIDE_A

	// First tie-break point (should switch after first point)
	m.applyTieBreakPoint(gomasterv1.Side_SIDE_A)

	if m.State.CurrentServer != gomasterv1.Side_SIDE_B {
		t.Fatalf("expected server to switch to B after first point, got %v", m.State.CurrentServer)
	}

	// Second point (no switch)
	m.applyTieBreakPoint(gomasterv1.Side_SIDE_B)
	if m.State.CurrentServer != gomasterv1.Side_SIDE_B {
		t.Fatalf("expected server to stay B after second point, got %v", m.State.CurrentServer)
	}

	// Third point (switch)
	m.applyTieBreakPoint(gomasterv1.Side_SIDE_A)
	if m.State.CurrentServer != gomasterv1.Side_SIDE_A {
		t.Fatalf("expected server to switch back to A after third point, got %v", m.State.CurrentServer)
	}
}
