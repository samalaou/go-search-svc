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
	logger, _ := newLogger()
	defer logger.Sync()

	telemetry.MustRegister()

	// Seed data
	items := []search.Item{
		{ID: "1", Title: "The Overstory", Tags: []string{"trees", "novel"}},
		{ID: "2", Title: "Plant Intelligence", Tags: []string{"plants", "nonfiction"}},
		{ID: "3", Title: "Mycelium Running", Tags: []string{"fungi", "ecology"}},
	}

	conn := getEnv("DATABASE_URL", "postgres://gosearch:gosearchpass@localhost:5432/gosearchdb?sslmode=disable")

	store, err := storage.NewPostgresStore(conn)
	if err != nil {
		logger.Fatal("cannot connect to postgres", zap.Error(err))
	}

	service := search.NewService(store)


	httpAddr := getEnv("HTTP_ADDR", ":8080")
	grpcAddr := getEnv("GRPC_ADDR", ":9090")

	httpServer := &http.Server{
		Addr:    httpAddr,
		Handler: httpapi.NewServer(service, logger).Router(),
	}

	grpcServer := grpc.NewServer()
	pb.RegisterSearchServiceServer(grpcServer, grpcapi.NewServer(service, logger))

	// Start HTTP server
	go func() {
		logger.Info("http server starting", zap.String("addr", httpAddr))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server error", zap.Error(err))
		}
	}()

	// Start gRPC server
	go func() {
		listener, err := net.Listen("tcp", grpcAddr)
		if err != nil {
			logger.Fatal("grpc listen error", zap.Error(err))
		}
		logger.Info("grpc server starting", zap.String("addr", grpcAddr))
		if err := grpcServer.Serve(listener); err != nil {
			logger.Error("grpc serve error", zap.Error(err))
		}
	}()

	// Wait for shutdown signal
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	logger.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Error("http shutdown error", zap.Error(err))
	}
	grpcServer.GracefulStop()
	logger.Info("shutdown complete")
}

// --- helpers ---

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func newLogger() (*zap.Logger, error) {
	cfg := zap.NewProductionConfig()
	cfg.Encoding = "json"
	cfg.OutputPaths = []string{"stdout"}
	cfg.ErrorOutputPaths = []string{"stderr"}
	return cfg.Build()
}
