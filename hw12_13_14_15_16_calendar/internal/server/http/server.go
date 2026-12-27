package internalhttp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/config"
)

const (
	httpIdleTimeout       = 5 * time.Second
	httpReadTimeout       = 5 * time.Second
	httpWriteTimeout      = 5 * time.Second
	httpReadHeaderTimeout = 5 * time.Second
	httpMaxHeaderBytes    = 10000
)

type Server struct {
	server *http.Server
	log    Logger
}

type Logger interface {
	Info(ctx context.Context, msg string, args ...any)
	Error(ctx context.Context, msg string, args ...any)
	Warn(ctx context.Context, msg string, args ...any)
	Debug(ctx context.Context, msg string, args ...any)
}

type Application interface { // TODO
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hello!"))
}

func NewServer(config config.ServerConf, logger Logger, app Application) *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/hello", helloHandler)
	handler := loggingMiddleware(mux, logger)
	return &Server{
		server: &http.Server{
			Addr:              fmt.Sprintf("%s:%d", config.Host, config.Port),
			Handler:           handler,
			ReadTimeout:       httpReadTimeout,
			IdleTimeout:       httpIdleTimeout,
			WriteTimeout:      httpWriteTimeout,
			ReadHeaderTimeout: httpReadHeaderTimeout,
			MaxHeaderBytes:    httpMaxHeaderBytes,
		},
		log: logger,
	}
}

func (s *Server) Start(ctx context.Context) error {
	// var lc net.ListenConfig

	// listener, err := lc.Listen(ctx, "tcp", s.config.Address)
	// if err != nil {
	// 	s.logger.Panic(ctx, "fail open port")
	// }
	// go func() {
	// 	err := s.server.ListenAndServe(listener)
	// 	if err != nil && !errors.Is(err, http.ErrServerClosed) {
	// 		s.logger.Panic(ctx, "fail start httpServer",
	// 			attribute.Err(err),
	// 		)
	// 	}
	// }()

	err := s.server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil

	// <-ctx.Done()
	// return nil
}

func (s *Server) Stop(ctx context.Context) error {
	err := s.server.Shutdown(ctx)
	if err != nil {
		return err
	}

	s.log.Info(ctx, "server stopped")
	return nil
}

// TODO
