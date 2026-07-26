package domain

import (
	"time"

	"github.com/google/uuid"
)

// Client — конечный заказчик агентства
type Client struct {
	ID        uuid.UUID
	AgencyID  uuid.UUID
	Name      string
	Slug      string
	CreatedAt time.Time
}
