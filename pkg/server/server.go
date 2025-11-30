package server

import (
	"net/http"

	"github.com/ReniPY/wether-service/Internal/handlers"
	"github.com/ReniPY/wether-service/Internal/repository"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	handlers *handlers.Handlers
}

func New(repo *repository.Repository) *Server {
	return &Server{
		handlers: handlers.NewHandlers(repo),
	}
}

func (s *Server) Run() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/weather/{city}", s.handlers.CityHandler)

	r.Get("/db/city", s.handlers.DbHandler)

	err := http.ListenAndServe(":8080", r)
	if err != nil {
		panic(err)
	}
}
