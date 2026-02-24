package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	gomasterv1 "github.com/greyskp/gomaster/gen/gomaster/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	client := gomasterv1.NewGomasterClient(conn)

	ctx := context.Background()
	matchID := "live-match"

	fmt.Println("🎾 Starting live match simulation...")

	for {
		// Generate a point
		state, _ := client.GetMatchStats(ctx, &gomasterv1.MatchRequest{
			MatchId: matchID,
		})
		playPoint(ctx, client, matchID, state.CurrentServer)

		// Query current state
		state, err := client.GetMatchStats(ctx, &gomasterv1.MatchRequest{
			MatchId: matchID,
		})
		if err != nil {
			log.Fatalf("query failed: %v", err)
		}

		if state.Finished {
			fmt.Println("\n🏆 MATCH FINISHED")
			fmt.Println("Winner:", state.Winner)
			break
		}

		time.Sleep(1200 * time.Millisecond)
	}
}

func playPoint(ctx context.Context, client gomasterv1.GomasterClient, matchID string, server gomasterv1.Side) {

	// Small pre-serve delay for realism
	time.Sleep(time.Duration(600+rand.Intn(600)) * time.Millisecond)

	// Unique ID generator per shot
	shotSeq := 0
	newShotID := func() string {
		shotSeq++
		return fmt.Sprintf("%s-%d-%d", matchID, time.Now().UnixNano(), shotSeq)
	}

	// Simulate serve
	firstServeIn := rand.Intn(100) > 30

	if !firstServeIn {
		// first serve fault
		sendShot(ctx, client, matchID, newShotID(), server, true, false, false)
		fmt.Printf("🎾 First serve fault for %v\n", server)

		secondServeIn := rand.Intn(100) > 20
		if !secondServeIn {
			// double fault
			sendShot(ctx, client, matchID, newShotID(), server, true, false, true)
			time.Sleep(300 * time.Millisecond)
			fmt.Println("⚠ Double fault")

			updated, _ := client.GetMatchStats(ctx, &gomasterv1.MatchRequest{
				MatchId: matchID,
			})
			printScore(updated)
			return
		}

		// second serve in
		isAce := rand.Intn(100) < 5
		sendShot(ctx, client, matchID, newShotID(), server, true, true, isAce)

		if isAce {
			time.Sleep(300 * time.Millisecond)
			fmt.Printf("💥 Ace on second serve for %v\n", server)
			updated, _ := client.GetMatchStats(ctx, &gomasterv1.MatchRequest{MatchId: matchID})
			printScore(updated)
			return
		} else {
			fmt.Printf("🎾 Second serve in for %v\n", server)
		}
	} else {
		// first serve in
		isAce := rand.Intn(100) < 15
		sendShot(ctx, client, matchID, newShotID(), server, true, true, isAce)

		if isAce {
			time.Sleep(300 * time.Millisecond)
			fmt.Printf("💥 Ace for %v\n", server)
			updated, _ := client.GetMatchStats(ctx, &gomasterv1.MatchRequest{MatchId: matchID})
			printScore(updated)
			return
		} else {
			fmt.Printf("🎾 First serve in for %v\n", server)
		}
	}

	// Rally
	hitter := otherSide(server)
	for {

		in := rand.Intn(100) > 15
		secondBounce := rand.Intn(100) < 20

		sendShot(ctx, client, matchID, newShotID(), hitter, false, in, secondBounce)

		if in && !secondBounce {
			fmt.Printf("Rally shot from %v\n", hitter)
		}

		if !in {
			time.Sleep(300 * time.Millisecond)
			fmt.Printf("❌ Error from %v\n", hitter)

			updated, _ := client.GetMatchStats(ctx, &gomasterv1.MatchRequest{
				MatchId: matchID,
			})

			printScore(updated)
			return
		}

		if in && secondBounce {
			time.Sleep(300 * time.Millisecond)
			fmt.Printf("🎯 Winner shot from %v\n", hitter)

			updated, _ := client.GetMatchStats(ctx, &gomasterv1.MatchRequest{
				MatchId: matchID,
			})
			printScore(updated)
			return
		}

		hitter = otherSide(hitter)
		time.Sleep(time.Duration(300+rand.Intn(300)) * time.Millisecond)
	}
}

func sendShot(ctx context.Context, client gomasterv1.GomasterClient,
	matchID, eventID string,
	side gomasterv1.Side,
	isServe bool,
	isIn bool,
	secondBounce bool,
) {

	client.IngestShot(ctx, &gomasterv1.ShotEvent{
		EventId:              eventID,
		MatchId:              matchID,
		IsServe:              isServe,
		IsIn:                 isIn,
		SecondBounceDetected: secondBounce,
		Side:                 side,
		Speed:                float64(rand.Intn(200)),
	})
}

func printScore(state *gomasterv1.MatchState) {
	if state == nil || state.Score == nil {
		fmt.Println("Score not available yet")
		return
	}

	var pointA, pointB string

	if state.IsTieBreak {
		pointA = fmt.Sprintf("%d", state.Score.PointA)
		pointB = fmt.Sprintf("%d", state.Score.PointB)
	} else {
		pointA, pointB = formatTennisPoints(
			int(state.Score.PointA),
			int(state.Score.PointB),
		)
	}

	fmt.Printf(
		"Score → Sets %d-%d | Games %d-%d | Points %s-%s\n",
		state.Score.SetA,
		state.Score.SetB,
		state.Score.GameA,
		state.Score.GameB,
		pointA,
		pointB,
	)
}

func formatTennisPoints(a, b int) (string, string) {
	if a >= 3 && b >= 3 {
		if a == b {
			return "40", "40"
		}
		if a == b+1 {
			return "AD", ""
		}
		if b == a+1 {
			return "", "AD"
		}
	}

	pointMap := map[int]string{
		0: "0",
		1: "15",
		2: "30",
		3: "40",
	}

	scoreA := pointMap[a]
	scoreB := pointMap[b]

	if scoreA == "" {
		scoreA = "40"
	}
	if scoreB == "" {
		scoreB = "40"
	}

	return scoreA, scoreB
}

func otherSide(s gomasterv1.Side) gomasterv1.Side {
	if s == gomasterv1.Side_SIDE_A {
		return gomasterv1.Side_SIDE_B
	}
	return gomasterv1.Side_SIDE_A
}
