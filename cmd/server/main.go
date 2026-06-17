package main

import (
	"log"
	"net"
	"os"

	"github.com/agaraman0/github-search/internal/github"
	"github.com/agaraman0/github-search/internal/service"
	pb "github.com/agaraman0/github-search/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "50051"
	}

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	ghClient := github.New()
	svc := service.New(ghClient)

	grpcServer := grpc.NewServer()
	pb.RegisterGithubSearchServiceServer(grpcServer, svc)

	reflection.Register(grpcServer)

	log.Printf("listening on :%s", port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
