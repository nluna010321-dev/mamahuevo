// =============================================================================
// TEMPLATE STUB — renombrar antes de usar en producción
//
// 1. Reemplaza "Example" / "example" / "examples" por el nombre de tu entidad.
// 2. Actualiza los DTOs importados desde models/.
// 3. Ajusta los comentarios Swagger (@Tags, @Router, @Param, etc.).
// 4. Renombra este archivo a <tu_entidad>_controller.go.
// =============================================================================

package controller

import (
	"net/http"

	"github.com/SIGsuite/TEMPLATE-BACKEND/models"
	"github.com/SIGsuite/TEMPLATE-BACKEND/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ExampleController struct {
	exampleService *service.ExampleService
}

func NewExampleController(exampleService *service.ExampleService) *ExampleController {
	return &ExampleController{exampleService: exampleService}
}

// ===== Controladores =====

// CreateExample godoc
// @Summary      Crear servicio
// @Description  Registra un nuevo ejemplo en el sistema
// @Tags         examples
// @Accept       json
// @Produce      json
// @Param        example  body      models.ExampleCreateDTO  true  "Datos del nuevo ejemplo"
// @Success      201      {string}  string
// @Failure      400      {object}  map[string]string
// @Failure      401      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Security     BearerAuth
// @Router       /examples/ [post]
func (c *ExampleController) CreateExample(ctx *gin.Context) {
	var dto models.ExampleCreateDTO

	if err := ctx.ShouldBindJSON(&dto); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, err := uuid.Parse(ctx.GetString("userId"))
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Token inválido"})
		return
	}

	if err := c.exampleService.Create(&dto, userID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, "Servicio creado con éxito.")
}

// GetAllExamples godoc
// @Summary      Obtener todos los ejemplos
// @Description  Retorna la lista completa de ejemplos registrados
// @Tags         examples
// @Produce      json
// @Success      200  {array}   models.Example
// @Failure      500  {object}  map[string]string
// @Security     BearerAuth
// @Router       /examples/ [get]
func (c *ExampleController) GetAllExamples(ctx *gin.Context) {
	results, err := c.exampleService.GetAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, results)
}

// GetExampleByID godoc
// @Summary      Obtener ejemplo por ID
// @Description  Retorna un ejemplo específico por su ID numérico
// @Tags         examples
// @Produce      json
// @Param        id   path      integer  true  "ID del ejemplo"
// @Success      200  {object}  models.Example
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Security     BearerAuth
// @Router       /examples/{id} [get]
func (c *ExampleController) GetExampleByID(ctx *gin.Context) {
	var serviceID models.ExampleIDUri

	if err := ctx.ShouldBindUri(&serviceID); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	result, err := c.exampleService.GetByID(serviceID.ExampleID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// UpdateExample godoc
// @Summary      Actualizar ejemplo
// @Description  Actualiza los datos de un ejemplo existente
// @Tags         examples
// @Accept       json
// @Produce      json
// @Param        example  body      models.ExampleUpdateDTO  true  "Datos del ejemplo a actualizar"
// @Success      200      {string}  string
// @Failure      400      {object}  map[string]string
// @Failure      401      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Security     BearerAuth
// @Router       /examples/ [put]
func (c *ExampleController) UpdateExample(ctx *gin.Context) {
	var dto models.ExampleUpdateDTO

	if err := ctx.ShouldBindJSON(&dto); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, err := uuid.Parse(ctx.GetString("userId"))
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Token inválido"})
		return
	}

	if err := c.exampleService.Update(&dto, userID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, "Ejemplo modificado con éxito.")
}

// DeleteExampleByID godoc
// @Summary      Eliminar ejemplo por ID
// @Description  Elimina (soft delete) un ejemplo a partir de su ID
// @Tags         examples
// @Produce      json
// @Param        id   path      integer  true  "ID del ejemplo"
// @Success      200  {string}  string
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Security     BearerAuth
// @Router       /examples/{id} [delete]
func (c *ExampleController) DeleteExampleByID(ctx *gin.Context) {
	var serviceID models.ExampleIDUri

	if err := ctx.ShouldBindUri(&serviceID); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	userID, err := uuid.Parse(ctx.GetString("userId"))
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Token inválido"})
		return
	}

	if err := c.exampleService.DeleteByID(serviceID.ExampleID, userID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, "Ejemplo eliminado con éxito.")
}
