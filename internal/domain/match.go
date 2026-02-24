package domain

import (
	gomasterv1 "github.com/greyskp/gomaster/gen/gomaster/v1"
)

type Match struct {
	State               *gomasterv1.MatchState
	currentServeAttempt int
}

func NewMatch(matchID string) *Match {
	return &Match{
		State: &gomasterv1.MatchState{
			Id: matchID,
			Score: &gomasterv1.Score{},
			PlayerA: &gomasterv1.PlayerStats{
				Side: gomasterv1.Side_SIDE_A,
			},
			PlayerB: &gomasterv1.PlayerStats{
				Side: gomasterv1.Side_SIDE_B,
			},
			CurrentServer: gomasterv1.Side_SIDE_A,
		},
	}
}

func otherSide(s gomasterv1.Side) gomasterv1.Side {
	if s == gomasterv1.Side_SIDE_A {
		return gomasterv1.Side_SIDE_B
	}
	return gomasterv1.Side_SIDE_A
}

func (m *Match) ApplyShot(shot *gomasterv1.ShotEvent) {
	if m.State.Finished {
		return
	}


	// Find who is hitting
	var player *gomasterv1.PlayerStats
	switch shot.Side {
	case gomasterv1.Side_SIDE_A:
		player = m.State.PlayerA
	case gomasterv1.Side_SIDE_B:
		player = m.State.PlayerB
	}

	if player == nil {
		return
	}

	if shot.IsServe {
		m.currentServeAttempt++

		// First serve stats
		if m.currentServeAttempt == 1 {
			player.TotalFirstServes++
			if shot.IsIn {
				player.FirstServesIn++
				if shot.Speed > player.FastestServe {
					player.FastestServe = shot.Speed
				}
			}
		}

		// Ace
		if shot.IsIn && shot.SecondBounceDetected {
			player.Aces++
			m.applyPoint(player.Side)
			m.currentServeAttempt = 0
			return
		}

		if !shot.IsIn {
			// Double fault
			if m.currentServeAttempt >= 2 {
				m.handleDoubleFault(player.Side)
				m.currentServeAttempt = 0
			}
			return
		}

		// Serve in
		m.currentServeAttempt = 0
		return
	}

	// Winner point
	if shot.IsIn && shot.SecondBounceDetected {
		player.Winners++
		m.applyPoint(player.Side)
	}

	// Rally shot
	if !shot.IsIn {
		m.handleError(player.Side)
		m.currentServeAttempt = 0
	}

}

func (m *Match) awardOpponentPoint(loser gomasterv1.Side) {
	var winner gomasterv1.Side
	if loser == gomasterv1.Side_SIDE_A {
		winner = gomasterv1.Side_SIDE_B
	} else {
		winner = gomasterv1.Side_SIDE_A
	}
	m.applyPoint(winner)
}

func (m *Match) applyPoint(winner gomasterv1.Side) {
	score := m.State.Score

	if m.State.IsTieBreak {
		m.applyTieBreakPoint(winner)
		return
	}

	// Check if this is a break point situation
	isBreak, returner := m.isBreakPointSituation()
	if isBreak {
		if returner == gomasterv1.Side_SIDE_A {
			m.State.PlayerA.TotalBreakPoints++
		} else {
			m.State.PlayerB.TotalBreakPoints++
		}
	}

	if winner == gomasterv1.Side_SIDE_A {
		score.PointA++
	} else {
		score.PointB++
	}

	// Game win logic
	if score.PointA >= 4 && score.PointA-score.PointB >= 2 {
		gameWinner := gomasterv1.Side_SIDE_A

		// Break point converted?
		if isBreak && returner == gameWinner {
			m.State.PlayerA.BreakPointsConverted++
		}

		score.GameA++
		score.PointA = 0
		score.PointB = 0
		m.State.CurrentServer = otherSide(m.State.CurrentServer)

		// Set tie-break logic
		if score.GameA == 6 && score.GameB == 6 {
			m.State.IsTieBreak = true
			score.PointA = 0
			score.PointB = 0
			return
		}
	}

	if score.PointB >= 4 && score.PointB-score.PointA >= 2 {
		gameWinner := gomasterv1.Side_SIDE_B

		// Break point converted?
		if isBreak && returner == gameWinner {
			m.State.PlayerB.BreakPointsConverted++
		}

		score.GameB++
		score.PointA = 0
		score.PointB = 0
		m.State.CurrentServer = otherSide(m.State.CurrentServer)

		// Set tie-break logic
		if score.GameA == 6 && score.GameB == 6 {
			m.State.IsTieBreak = true
			score.PointA = 0
			score.PointB = 0
			return
		}
	}

	// Set win logic, reset the other stats
	if score.GameA >= 6 && score.GameA-score.GameB >= 2 {
		m.State.CompletedSets = append(m.State.CompletedSets, &gomasterv1.SetResult{
			GamesA: score.GameA,
			GamesB: score.GameB,
		})
		score.SetA++
		score.GameA = 0
		score.GameB = 0
		score.PointA = 0
		score.PointB = 0
		m.State.IsTieBreak = false
		m.currentServeAttempt = 0
	}

	if score.GameB >= 6 && score.GameB-score.GameA >= 2 {
		m.State.CompletedSets = append(m.State.CompletedSets, &gomasterv1.SetResult{
			GamesA: score.GameA,
			GamesB: score.GameB,
		})
		score.SetB++
		score.GameA = 0
		score.GameB = 0
		score.PointA = 0
		score.PointB = 0
		m.State.IsTieBreak = false
		m.currentServeAttempt = 0
	}

	// Match win logic
	if score.SetA == 2 {
		m.State.Finished = true
		m.State.Winner = gomasterv1.Side_SIDE_A
	}

	if score.SetB == 2 {
		m.State.Finished = true
		m.State.Winner = gomasterv1.Side_SIDE_B
	}
}

func (m *Match) handleError(side gomasterv1.Side) {
	if side == gomasterv1.Side_SIDE_A {
		m.State.PlayerA.Errors++
	} else {
		m.State.PlayerB.Errors++
	}
	m.awardOpponentPoint(side)
}

func (m *Match) handleDoubleFault(side gomasterv1.Side) {
	if side == gomasterv1.Side_SIDE_A {
		m.State.PlayerA.DoubleFaults++
	} else {
		m.State.PlayerB.DoubleFaults++
	}
	m.awardOpponentPoint(side)
}

func (m *Match) applyTieBreakPoint(winner gomasterv1.Side) {
	score := m.State.Score

	if winner == gomasterv1.Side_SIDE_A {
		score.PointA++
	} else {
		score.PointB++
	}

	// Switch server after the first server and then every 2 serves
	totalPoints := score.PointA + score.PointB
	if totalPoints%2 == 1 {
		m.State.CurrentServer = otherSide(m.State.CurrentServer)
	}

	// First to 7, win by 2
	if score.PointA >= 7 && score.PointA-score.PointB >= 2 {
		score.GameA++
		m.winTieBreak(gomasterv1.Side_SIDE_A)
	}

	if score.PointB >= 7 && score.PointB-score.PointA >= 2 {
		score.GameB++
		m.winTieBreak(gomasterv1.Side_SIDE_B)
	}
}

func (m *Match) winTieBreak(winner gomasterv1.Side) {
	score := m.State.Score

	m.State.CompletedSets = append(m.State.CompletedSets, &gomasterv1.SetResult{
		GamesA: score.GameA,
		GamesB: score.GameB,
	})

	if winner == gomasterv1.Side_SIDE_A {
		score.SetA++
	} else {
		score.SetB++
	}

	// Reset for next set
	score.GameA = 0
	score.GameB = 0
	score.PointA = 0
	score.PointB = 0

	m.State.IsTieBreak = false

	// Check match end
	if score.SetA == 2 {
		m.State.Finished = true
		m.State.Winner = gomasterv1.Side_SIDE_A
	}
	if score.SetB == 2 {
		m.State.Finished = true
		m.State.Winner = gomasterv1.Side_SIDE_B
	}
}

func (m *Match) isBreakPointSituation() (isBreak bool, returner gomasterv1.Side) {
	score := m.State.Score

	if m.State.IsTieBreak {
		return false, 0
	}

	server := m.State.CurrentServer
	returner = otherSide(server)

	if server == gomasterv1.Side_SIDE_A {
		if score.PointB >= 3 && score.PointB >= score.PointA+1 {
			return true, returner
		}
	}

	if server == gomasterv1.Side_SIDE_B {
		if score.PointA >= 3 && score.PointA >= score.PointB+1 {
			return true, returner
		}
	}

	return false, 0
}
