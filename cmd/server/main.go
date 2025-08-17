package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"go.uber.org/zap"

	"github.com/samalaou/go-search-svc/internal/grpcapi"
	"github.com/samalaou/go-search-svc/internal/httpapi"
	"github.com/samalaou/go-search-svc/internal/search"
	"github.com/samalaou/go-search-svc/internal/storage"
	"github.com/samalaou/go-search-svc/internal/telemetry"
	pb "github.com/samalaou/go-search-svc/proto"
)

func main() {
	log, _ := telemetryLogger()
	defer log.Sync()

	telemetry.MustRegister()

	seed := []search.Item{
		{ID: "1", Title: "The Overstory", Tags: []string{"trees","novel"}},
		{ID: "2", Title: "Plant Intelligence", Tags: []string{"plants","nonfiction"}},
		{ID: "3", Title: "Mycelium Running", Tags: []string{"fungi","ecology"}},
	}
	store := storage.NewMemoryStore(seed)
	svc := search.NewService(store)

	httpSrv := httpapi.NewServer(svc, log)
	grpcSrv := grpcapi.NewServer(svc, log)

	httpAddr := getEnv("HTTP_ADDR", ":8080")
	grpcAddr := getEnv("GRPC_ADDR", ":9090")

	// Start HTTP
	httpServer := &http.Server{Addr: httpAddr, Handler: httpSrv.Router()}
	go func() {
		log.Info("http server starting", zap.String("addr", httpAddr))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("http server error", zap.Error(err))
		}
	}()

	// Start gRPC
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil { log.Fatal("grpc listen error", zap.Error(err)) }
	gs := grpc.NewServer()
	pb.RegisterSearchServiceServer(gs, grpcSrv)
	go func() {
		log.Info("grpc server starting", zap.String("addr", grpcAddr))
		if err := gs.Serve(lis); err != nil {
			log.Fatal("grpc serve error", zap.Error(err))
		}
	}()

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Info("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
	gs.GracefulStop()
	log.Info("bye")
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" { return v }
	return def
}

func telemetryLogger() (*zap.Logger, error) {
	cfg := zap.NewProductionConfig()
	cfg.Encoding = "json"
	cfg.OutputPaths = []string{"stdout"}
	cfg.ErrorOutputPaths = []string{"stderr"}
	return cfg.Build()
}
