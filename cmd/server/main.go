package main

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"

	gomasterv1 "github.com/greyskp/gomaster/gen/gomaster/v1"
	cloudsync "github.com/greyskp/gomaster/internal/cloudsync"
	"github.com/greyskp/gomaster/internal/server"
	"github.com/greyskp/gomaster/internal/storage"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	store, err := storage.NewEventStore("gomaster.db")
	if err != nil {
		log.Fatalf("failed to initialize store: %v", err)
	}

	grpcServer := grpc.NewServer()
	svc := server.NewGomasterServer(store)
	ctx := context.Background()

	syncer, err := cloudsync.NewFirestoreSync(ctx)
	if err != nil {
		log.Fatalf("failed to init firestore: %v", err)
	}

	svc.SetSyncer(syncer)

	if err := svc.ReplayAll(ctx); err != nil {
		log.Fatalf("failed to replay events: %v", err)
	}

	go svc.StartBackgroundSync(ctx)

	gomasterv1.RegisterGomasterServer(grpcServer, svc)

	log.Println("gRPC server listening on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
