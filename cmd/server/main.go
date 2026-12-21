package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"os/signal"
	"syscall"
	"time"

	"github.com/bazueva/goph-keeper/internal/app"
	grpchandlers "github.com/bazueva/goph-keeper/internal/handlers/grpc"
	"github.com/bazueva/goph-keeper/internal/handlers/grpc/interceptors"
	"github.com/bazueva/goph-keeper/internal/infrastructure/postgres"
	"github.com/bazueva/goph-keeper/internal/infrastructure/token"
	sessionrepo "github.com/bazueva/goph-keeper/internal/repository/session"
	userrepo "github.com/bazueva/goph-keeper/internal/repository/user"
	sessionservice "github.com/bazueva/goph-keeper/internal/services/session"
	userservice "github.com/bazueva/goph-keeper/internal/services/user"
	"github.com/bazueva/goph-keeper/proto"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func main() {
	cfg, err := readConfig()
	if err != nil {
		panic(err)
	}

	initLogger(&cfg)
	defer syncLogger(cfg.logger)

	tokenService, err := token.NewService(token.Config{
		SecretKey:       cfg.JWTSecretKey,
		AccessTokenTTL:  cfg.AccessTokenTTL,
		RefreshTokenTTL: cfg.RefreshTokenTTL,
		Issuer:          "gophkeeper",
	})
	if err != nil {
		panic(err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
	)
	defer stop()

	db, err := initPostgres(ctx, cfg)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	userRepository := userrepo.NewRepository(db)
	sessionRepository := sessionrepo.NewRepository(db)

	userService := userservice.NewService(userRepository, cfg.logger)
	sessionService := sessionservice.NewService(
		sessionRepository,
		tokenService,
	)

	application := app.NewApp(
		userService,
		sessionService,
		cfg.logger,
	)

	if err := startGRPCServer(
		ctx,
		cfg,
		application,
		sessionService,
	); err != nil {
		cfg.logger.Error("gRPC server error", zap.Error(err))
	}

	cfg.logger.Info("Application stopped")
}

func initLogger(cfg *config) {
	var err error

	cfg.logger, err = zap.NewProduction(
		zap.AddStacktrace(zap.ErrorLevel),
	)
	if err != nil {
		panic(err)
	}
}

func syncLogger(logger *zap.Logger) {
	if err := logger.Sync(); err != nil {
		log.Printf("failed to sync logger: %v", err)
	}
}

func initPostgres(ctx context.Context, cfg config) (*sql.DB, error) {
	db, err := postgres.New(ctx, postgres.Config{
		DSN:             cfg.DatabaseDSN,
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: 30 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
		ConnectTimeout:  5 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize postgres: %w", err)
	}

	cfg.logger.Info("PostgreSQL connection established")

	return db, nil
}

func startGRPCServer(
	ctx context.Context,
	cfg config,
	application grpchandlers.Application,
	sessionService interceptors.SessionService,
) error {
	listener, err := net.Listen("tcp", cfg.GRPCAddress.String())
	if err != nil {
		return fmt.Errorf("create grpc listener: %w", err)
	}
	defer listener.Close()

	tlsCredentials, err := loadTLSCredentials(
		cfg.TLSCertFile,
		cfg.TLSKeyFile,
	)
	if err != nil {
		return err
	}

	server := grpc.NewServer(
		grpc.Creds(tlsCredentials),
		grpc.ChainUnaryInterceptor(
			interceptors.NewAuthInterceptor(sessionService),
		),
	)

	proto.RegisterAuthServiceServer(
		server,
		grpchandlers.NewAuthHandler(application),
	)

	return runServer(
		ctx,
		func() error {
			cfg.logger.Info(
				"gRPC server started",
				zap.String("address", listener.Addr().String()),
			)

			err := server.Serve(listener)
			if errors.Is(err, grpc.ErrServerStopped) {
				return nil
			}

			return err
		},
		func(ctx context.Context) error {
			cfg.logger.Info("Stopping gRPC server")

			stopOnTimeout := context.AfterFunc(ctx, server.Stop)
			defer stopOnTimeout()

			server.GracefulStop()

			return nil
		},
	)
}

func loadTLSCredentials(
	certFile string,
	keyFile string,
) (credentials.TransportCredentials, error) {
	tlsCredentials, err := credentials.NewServerTLSFromFile(
		certFile,
		keyFile,
	)
	if err != nil {
		return nil, fmt.Errorf("load TLS credentials: %w", err)
	}

	return tlsCredentials, nil
}

func runServer(
	ctx context.Context,
	serve func() error,
	shutdown func(context.Context) error,
) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var g errgroup.Group

	g.Go(func() error {
		defer cancel()

		return serve()
	})

	g.Go(func() error {
		<-ctx.Done()

		shutdownCtx, shutdownCancel := context.WithTimeout(
			context.Background(),
			30*time.Second,
		)
		defer shutdownCancel()

		return shutdown(shutdownCtx)
	})

	return g.Wait()
}
