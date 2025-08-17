package grpcapi

import (
	"context"

	"go.uber.org/zap"

	"github.com/samalaou/go-search-svc/internal/search"
	pb "github.com/samalaou/go-search-svc/proto"
)

type Server struct {
	pb.UnimplementedSearchServiceServer
	svc *search.Service
	log *zap.Logger
}

func NewServer(svc *search.Service, log *zap.Logger) *Server {
	return &Server{svc: svc, log: log}
}

func (s *Server) GetItem(ctx context.Context, req *pb.GetItemRequest) (*pb.GetItemResponse, error) {
	it, ok := s.svc.Get(req.GetId())
	if !ok { return &pb.GetItemResponse{}, nil }
	return &pb.GetItemResponse{Item: toPb(it)}, nil
}

func (s *Server) Search(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error) {
	items := s.svc.Search(req.GetQ())
	out := make([]*pb.Item, 0, len(items))
	for _, it := range items { out = append(out, toPb(it)) }
	return &pb.SearchResponse{Items: out}, nil
}

func (s *Server) AddItem(ctx context.Context, req *pb.AddItemRequest) (*pb.AddItemResponse, error) {
	it := fromPb(req.GetItem())
	if err := s.svc.Add(it); err != nil { return nil, err }
	return &pb.AddItemResponse{Item: toPb(it)}, nil
}

func toPb(i search.Item) *pb.Item { return &pb.Item{Id: i.ID, Title: i.Title, Tags: i.Tags} }
func fromPb(i *pb.Item) search.Item { return search.Item{ID: i.GetId(), Title: i.GetTitle(), Tags: i.GetTags()} }
