package web

import (
	"time"

	"github.com/Frank-Macedo/lab-forecast-otel/AppForecast/api/handlers"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
)

type Server struct {
}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) CreateServer() *chi.Mux {

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Logger)
	router.Use(middleware.Timeout(60 * time.Second))
	router.Get("/temperature/{cep}", handlers.GetTemperature)
	router.Get("/", handlers.Welcome)
	return router

}
