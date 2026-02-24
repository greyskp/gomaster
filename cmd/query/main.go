package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"strconv"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	gomasterv1 "github.com/greyskp/gomaster/gen/gomaster/v1"
)

func main() {
	matchID := flag.String("match", "live-match", "match id")
	addr := flag.String("addr", "localhost:50051", "grpc address")
	flag.Parse()

	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := gomasterv1.NewGomasterClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.GetMatchStats(ctx, &gomasterv1.MatchRequest{MatchId: *matchID})
	if err != nil {
		log.Fatalf("could not query: %v", err)
	}

	if resp.Score == nil {
		log.Printf("match=%s (no score yet)", resp.Id)
		return
	}

	fmt.Printf("\nmatch=%s \n Sets %d-%d \n Games %d-%d \n Points %s-%s \n Completed Sets %s\n",
		resp.Id,
		resp.Score.SetA, resp.Score.SetB,
		resp.Score.GameA, resp.Score.GameB,
		displayPoint(resp, resp.Score.PointA), displayPoint(resp, resp.Score.PointB),
		resp.CompletedSets,
	)
	fmt.Println("---------------")
	fmt.Printf("Stats Player A: \n Aces: %d \n Winners: %d \n Fastest Serve: %f \n First Serves in: %d/%d \n Double Faults: %d \n Break points converted: %d/%d \n",
		resp.PlayerA.Aces, resp.PlayerA.Winners, resp.PlayerA.FastestServe, resp.PlayerA.FirstServesIn, resp.PlayerA.TotalFirstServes, resp.PlayerA.DoubleFaults, resp.PlayerA.BreakPointsConverted, resp.PlayerA.TotalBreakPoints,
	)
	fmt.Printf("Stats Player B: \n Aces: %d \n Winners: %d \n Fastest Serve: %f \n First Serves in: %d/%d \n Double Faults: %d \n Break points converted: %d/%d \n",
		resp.PlayerB.Aces, resp.PlayerB.Winners, resp.PlayerB.FastestServe, resp.PlayerB.FirstServesIn, resp.PlayerB.TotalFirstServes, resp.PlayerB.DoubleFaults, resp.PlayerB.BreakPointsConverted, resp.PlayerB.TotalBreakPoints,
	)
}

func displayPoint(state *gomasterv1.MatchState, point uint64) string {
	if state.Score.GameA != 6 || state.Score.GameB != 6 {
		switch point {
		case 0:
			return "0"
		case 1:
			return "15"
		case 2:
			return "30"
		case 3:
			return "40"
		default:
			return "40"
		}
	} else {
		return strconv.Itoa(int(point))
	}

}
