package domain

import (
	"time"

	"github.com/google/uuid"
)

// Agency — платящий тенант системы. Все User, Client, Target существуют
// в контексте какой-то Agency. Это корень изоляции данных (multi-tenant boundary):
// любой SQL-запрос к targets/clients обязан фильтроваться через agency_id,
// прямо или через JOIN.
type Agency struct {
	ID        uuid.UUID
	Name      string
	PlanID    int64
	CreatedAt time.Time
}
