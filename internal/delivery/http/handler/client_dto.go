package handler

import (
	"goaconly/internal/domain"
	"time"
)

// CreateClientRequest — тело запроса на создание клиента агентства.
type CreateClientRequest struct {
	Name string `json:"name"`
}

type ClientResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	CreatedAt string `json:"created_at"`
}

func toClientResponse(c domain.Client) ClientResponse {
	return ClientResponse{
		ID:        c.ID.String(),
		Name:      c.Name,
		Slug:      c.Slug,
		CreatedAt: c.CreatedAt.Format(time.RFC3339),
	}
}
