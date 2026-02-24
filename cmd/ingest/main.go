package main

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"

	gomasterv1 "github.com/greyskp/gomaster/gen/gomaster/v1"
	domain "github.com/greyskp/gomaster/internal/domain"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := gomasterv1.NewGomasterClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	shots := GenerateShots()

	for _, event := range shots {
		resp, err := client.IngestShot(ctx, event)
		if err != nil {
			log.Fatalf("could not ingest: %v", err)
		}

		log.Printf("Response: accepted=%v message=%s", resp.Accepted, resp.Message)
	}
}

func GenerateShots() []*gomasterv1.ShotEvent {
	res := []*gomasterv1.ShotEvent{}
	m := domain.NewMatch("match-1")

	event := &gomasterv1.ShotEvent{
		EventId:              "event1",
		MatchId:              m.State.GetId(),
		OccurredAt:           timestamppb.Now(),
		IsServe:              true,
		IsIn:                 true,
		Side:                 gomasterv1.Side_SIDE_A,
		Speed:                180.0,
		SecondBounceDetected: false,
	}
	res = append(res, event)

	event2 := &gomasterv1.ShotEvent{
		EventId:              "event2",
		MatchId:              m.State.GetId(),
		OccurredAt:           timestamppb.Now(),
		IsServe:              false,
		IsIn:                 true,
		Side:                 gomasterv1.Side_SIDE_B,
		Speed:                113.0,
		SecondBounceDetected: false,
	}
	res = append(res, event2)

	event3 := &gomasterv1.ShotEvent{
		EventId:              "event3",
		MatchId:              m.State.GetId(),
		OccurredAt:           timestamppb.Now(),
		IsServe:              false,
		IsIn:                 false,
		Side:                 gomasterv1.Side_SIDE_A,
		Speed:                64.0,
		SecondBounceDetected: false,
	}
	res = append(res, event3)

	return res
}
