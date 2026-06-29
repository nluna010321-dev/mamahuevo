// =============================================================================
// TEMPLATE STUB — renombrar antes de usar en producción
//
// 1. Reemplaza "Example" / "ExampleID" por los campos de tu entidad.
// 2. Ajusta los tags db/json/example según tu esquema de base de datos.
// 3. Agrega o quita campos según la lógica de negocio.
// 4. Renombra este archivo a <tu_entidad>.go.
// =============================================================================

package models

import (
	"time"

	"github.com/google/uuid"
)

type Example struct {
	ExampleID int64      `db:"example_id" example:"80"`
	Name      string     `db:"name" example:"example"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at" json:"deleted_at"`
	CreatedBy uuid.UUID  `db:"created_by" json:"created_by"`
	UpdatedBy uuid.UUID  `db:"updated_by" json:"updated_by"`
	DeletedBy *uuid.UUID `db:"deleted_by" json:"deleted_by"`
}

type ExampleCreateDTO struct {
	Name string `db:"name" example:"example"`
}

type ExampleUpdateDTO struct {
	ExampleID int64  `db:"example_id" example:"80"`
	Name      string `db:"name" example:"example"`
}

type ExampleIDUri struct {
	ExampleID int64 `uri:"example_id" binding:"required,gte=1"`
}
