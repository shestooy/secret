package server

import (
	"context"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
	"net/http"
	"os"
	"os/signal"
	"secret/internal/config"
	"secret/internal/logger"
	"secret/internal/repository"
	"secret/internal/transport/handlers"
	"secret/internal/transport/middlewares"
	"syscall"
)

type Server struct {
	mux         *mux.Router
	userHandler *handlers.UserHandler
}

// todo
func NewServer(ctx context.Context, cfg *config.Config) (*Server, error) {
	//templates := template.Must(template.ParseGlob(cfg.PathToHTML))
	zapLog, err := logger.Initialize(cfg.LogLevel)
	if err != nil {
		return nil, err
	}

	repo, err := repository.NewRepository(cfg)
	if err != nil {
		return nil, err
	}

	userHandler := &handlers.UserHandler{
		//Tmpl:    templates,
		Logger:  zapLog,
		Storage: repo,
	}

	r := mux.NewRouter()
	//r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir(cfg.PathToStatic))))

	apiGroup := r.PathPrefix("/api").Subrouter()
	apiGroup.Use(middlewares.LoggingMiddleware(zapLog))
	apiGroup.HandleFunc("/dashboard", userHandler.DashBoard).Methods(http.MethodGet)

	//todo
	//r.PathPrefix("/").HandlerFunc(userHandler.Index)

	return &Server{mux: r, userHandler: userHandler}, nil
}

func (s *Server) Run(cfg *config.Config) error {
	s.userHandler.Logger.Info("Start server with cfg:", cfg)
	return http.ListenAndServe(cfg.ServerEndPoint, s.mux)
}

func Start() error {
	ctx, cancel := context.WithCancel(context.Background())

	cfg := config.GetServerCfg()
	s, err := NewServer(ctx, cfg)
	if err != nil {
		cancel()
		return err
	}

	errChan := make(chan error, 1)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		errChan <- s.Run(cfg)
	}()

	for {
		select {
		case err = <-errChan:
			s.userHandler.Logger.Info("Start error", zap.Error(err))
			cancel()
			return err
		case <-stop:
			s.userHandler.Logger.Info("Shutting down server...")
			cancel()
			return nil
		}
	}
}
