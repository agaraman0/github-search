package service

import (
	"context"
	"log"

	"github.com/agaraman0/github-search/internal/github"
	pb "github.com/agaraman0/github-search/pb"
)

type SearchService struct {
	pb.UnimplementedGithubSearchServiceServer
	gh *github.Client
}

func New(gh *github.Client) *SearchService {
	return &SearchService{gh: gh}
}

func (s *SearchService) Search(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error) {
	if req.GetSearchTerm() == "" {
		return &pb.SearchResponse{}, nil
	}

	log.Printf("search: term=%q user=%q", req.GetSearchTerm(), req.GetUser())

	items, err := s.gh.SearchCode(ctx, req.GetSearchTerm(), req.GetUser())
	if err != nil {
		log.Printf("github search error: %v", err)
		return nil, err
	}

	results := make([]*pb.Result, 0, len(items))
	for _, item := range items {
		results = append(results, &pb.Result{
			FileUrl: item.FileURL,
			Repo:    item.Repo,
		})
	}

	log.Printf("returning %d results", len(results))
	return &pb.SearchResponse{Results: results}, nil
}
