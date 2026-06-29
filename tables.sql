package models

import (
	"time"

	"github.com/google/uuid"
)

type Role struct {
	Id          int64     `json:"id" example:"80"`
	Name        string    `json:"name" example:"tecnico"`
	Description string    `json:"description" example:"Se encaga de realizar las reparaciones correspondientes."`
	CreatedAt   time.Time `json:"createdAt" example:"f93021eb-5be2-48cf-8f5e-971edaeda4d6"`
	CreatedBy   uuid.UUID `json:"createdBy" example:"f93021eb-5be2-48cf-8f5e-971edaeda4d6"`
}
