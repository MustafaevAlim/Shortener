package handlers

import "shortener/internal/repository"

type Handler struct {
	DB    repository.Storager
	Cache repository.Cacher
}

func NewHandler(db repository.Storager, c repository.Cacher) *Handler {
	return &Handler{DB: db, Cache: c}
}
