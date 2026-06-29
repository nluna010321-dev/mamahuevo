// =============================================================================
// TEMPLATE STUB — renombrar antes de usar en producción
//
// 1. Reemplaza "Example" / "example" / "examples" por el nombre de tu entidad.
// 2. Ajusta los path params (:service_id) para que coincidan con tu entidad.
// 3. Registra la función en routes.go dentro del grupo secured o authenticated.
// 4. Renombra este archivo a <tu_entidad>_routes.go.
// =============================================================================

package routes

import (
	"github.com/SIGsuite/TEMPLATE-BACKEND/controller"
	"github.com/SIGsuite/TEMPLATE-BACKEND/service"
	"github.com/gin-gonic/gin"
)

func InitExampleRoutes(rg *gin.RouterGroup, exampleService *service.ExampleService) {
	c := controller.NewExampleController(exampleService)

	examples := rg.Group("/examples")
	{
		examples.POST("/", c.CreateExample)
		examples.GET("/", c.GetAllExamples)
		examples.GET("/:service_id", c.GetExampleByID)
		examples.PUT("/", c.UpdateExample)
		examples.DELETE("/:service_id", c.DeleteExampleByID)
	}
}
