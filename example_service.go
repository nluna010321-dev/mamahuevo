// =============================================================================
// TEMPLATE STUB — renombrar antes de usar en producción
//
// 1. Reemplaza "Example" / "example" / "examples" por el nombre de tu entidad.
// 2. Actualiza las queries SQL (tabla, columnas, cláusulas WHERE) según tu schema.
// 3. Usa pgx.RowToStructByName para mapear resultados automáticamente
//    (los campos del struct deben coincidir con los alias de columna en el SELECT).
// 4. Renombra este archivo a <tu_entidad>_repository.go.
// =============================================================================

package repository

import (
	"context"

	"github.com/SIGsuite/TEMPLATE-BACKEND/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ExampleRepository struct {
	DB *pgxpool.Pool
}

func NewExampleRepository(db *pgxpool.Pool) *ExampleRepository {
	return &ExampleRepository{DB: db}
}

// ===== Repositorio =====

func (r *ExampleRepository) Create(example *models.ExampleCreateDTO, userID uuid.UUID) error {
	query := `
		INSERT INTO examples (name, created_by, updated_by)
		VALUES ($1, $2, $3)
	`
	_, err := r.DB.Exec(context.Background(), query,
		example.Name, userID, userID,
	)
	return err
}

func (r *ExampleRepository) GetAll() ([]models.Example, error) {
	query := `
		SELECT example_id, name, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by
		FROM examples
		WHERE deleted_at IS NULL
	`
	rows, err := r.DB.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[models.Example])
}

func (r *ExampleRepository) GetByID(id int64) (models.Example, error) {
	query := `
		SELECT example_id, name, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by
		FROM examples
		WHERE service_id = $1
		AND deleted_at IS NULL
	`
	rows, err := r.DB.Query(context.Background(), query, id)
	if err != nil {
		return models.Example{}, err
	}
	return pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Example])
}

func (r *ExampleRepository) Update(example *models.ExampleUpdateDTO, userID uuid.UUID) error {
	query := `
		UPDATE examples
		SET name = $1, updated_by = $2
		WHERE service_id = $3
	`
	_, err := r.DB.Exec(context.Background(), query,
		example.Name, userID, example.ExampleID,
	)
	return err
}

func (r *ExampleRepository) DeleteByID(id int64, userID uuid.UUID) error {
	query := `
		UPDATE examples
		SET deleted_by = $1
		WHERE example_id = $2
	`
	_, err := r.DB.Exec(context.Background(), query, userID, id)
	return err
}
