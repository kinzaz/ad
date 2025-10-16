// internal/server/grpc.go
package server

import (
	"context"
	"fmt"
	"github.com/kinzaz/ad/api-gateway/internal/config"
	"google.golang.org/grpc/stats"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	pb "github.com/kinzaz/ad/types/pb/gen/click"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

type clickService struct {
	pb.UnimplementedClickServiceServer
	logger *zap.Logger
}

type prometheusStatsHandler struct{}

func (p *prometheusStatsHandler) TagRPC(ctx context.Context, info *stats.RPCTagInfo) context.Context {
	return ctx
}

func (p *prometheusStatsHandler) HandleRPC(ctx context.Context, stat stats.RPCStats) {
}

func (p *prometheusStatsHandler) TagConn(ctx context.Context, info *stats.ConnTagInfo) context.Context {
	return ctx
}

func (p *prometheusStatsHandler) HandleConn(ctx context.Context, stat stats.ConnStats) {
}
func Run(cfg *config.Config, logger *zap.Logger) error {
	// Создаём gRPC-сервер
	grpcServer := buildGRPCServer(cfg, logger)

	pb.RegisterClickServiceServer(grpcServer, &clickService{logger: logger})
	healthSrv := health.NewServer()
	healthSrv.SetServingStatus("ad.ClickService", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(grpcServer, healthSrv)

	if cfg.Server.EnableReflection {
		reflection.Register(grpcServer)
	}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Server.GRPCPort))
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	go func() {
		logger.Info("gRPC server starting", zap.Int("port", cfg.Server.GRPCPort))
		if err := grpcServer.Serve(lis); err != nil {
			logger.Error("gRPC server failed", zap.Error(err))
		}
	}()

	if cfg.Metrics.Enabled {
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	_, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	grpcServer.GracefulStop()
	logger.Info("gRPC server stopped")

	return nil
}

func buildGRPCServer(cfg *config.Config, logger *zap.Logger) *grpc.Server {
	loggingFunc := logging.LoggerFunc(func(ctx context.Context, lvl logging.Level, msg string, fields ...any) {
		// ... ваша логика с уровнями и zap.Any
	})

	opts := []grpc.ServerOption{
		grpc.StatsHandler(&prometheusStatsHandler{}),
		grpc.ChainUnaryInterceptor(
			logging.UnaryServerInterceptor(loggingFunc),
			recovery.UnaryServerInterceptor(),
		),
	}

	if cfg.Server.TLS.Enabled {
		creds, err := credentials.NewServerTLSFromFile(cfg.Server.TLS.CertFile, cfg.Server.TLS.KeyFile)
		if err != nil {
			logger.Fatal("TLS load failed", zap.Error(err))
		}
		opts = append(opts, grpc.Creds(creds))
	}

	return grpc.NewServer(opts...)
}
