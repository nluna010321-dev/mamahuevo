// =============================================================================
// TEMPLATE STUB — renombrar antes de usar en producción
//
// 1. Reemplaza "Example" / "example" / "examples" por el nombre de tu entidad.
// 2. Actualiza los imports de PROTO para apuntar al paquete correcto.
// 3. Ajusta los métodos RPC según lo definido en tu .proto.
// 4. Renombra este archivo a <tu_entidad>_server.go.
// =============================================================================

package connectsrv

import (
	"context"
	"fmt"
	"net/http"

	"connectrpc.com/connect"
	pb "github.com/SIGsuite/PROTO/example"
	"github.com/SIGsuite/PROTO/example/exampleconnect"
	"github.com/SIGsuite/TEMPLATE-BACKEND/models"
	"github.com/SIGsuite/TEMPLATE-BACKEND/service"
	"github.com/google/uuid"
)

type ExampleConnectServer struct {
	exampleconnect.UnimplementedExampleServiceHandler
	exampleService *service.ExampleService
}

func NewExampleConnectServer(exampleService *service.ExampleService) *ExampleConnectServer {
	return &ExampleConnectServer{exampleService: exampleService}
}

func NewHandler(srv *ExampleConnectServer, opts ...connect.HandlerOption) (string, http.Handler) {
	return exampleconnect.NewExampleServiceHandler(srv, opts...)
}

// ─────────────────────────────────────────────────────────────────────────────

func (s *ExampleConnectServer) CreateExample(ctx context.Context, req *connect.Request[pb.CreateExampleRequest]) (*connect.Response[pb.CreateExampleResponse], error) {
	if req.Msg.Name == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("name es obligatorio"))
	}

	userID, err := uuid.Parse(req.Msg.UserId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("user_id inválido"))
	}

	if err := s.exampleService.Create(&models.ExampleCreateDTO{Name: req.Msg.Name}, userID); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("error creando ejemplo: %v", err))
	}

	return connect.NewResponse(&pb.CreateExampleResponse{}), nil
}

func (s *ExampleConnectServer) GetAllExamples(ctx context.Context, req *connect.Request[pb.GetAllExamplesRequest]) (*connect.Response[pb.GetAllExamplesResponse], error) {
	examples, err := s.exampleService.GetAll()
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("error obteniendo ejemplos: %v", err))
	}

	msgs := make([]*pb.ExampleMessage, 0, len(examples))
	for _, e := range examples {
		msgs = append(msgs, toProto(e))
	}

	return connect.NewResponse(&pb.GetAllExamplesResponse{Examples: msgs}), nil
}

func (s *ExampleConnectServer) GetExampleByID(ctx context.Context, req *connect.Request[pb.GetExampleByIDRequest]) (*connect.Response[pb.GetExampleByIDResponse], error) {
	if req.Msg.ExampleId <= 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("example_id debe ser mayor a 0"))
	}

	example, err := s.exampleService.GetByID(req.Msg.ExampleId)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("ejemplo no encontrado: %v", err))
	}

	return connect.NewResponse(&pb.GetExampleByIDResponse{Example: toProto(example)}), nil
}

func (s *ExampleConnectServer) UpdateExample(ctx context.Context, req *connect.Request[pb.UpdateExampleRequest]) (*connect.Response[pb.UpdateExampleResponse], error) {
	if req.Msg.ExampleId <= 0 || req.Msg.Name == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("example_id y name son obligatorios"))
	}

	userID, err := uuid.Parse(req.Msg.UserId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("user_id inválido"))
	}

	dto := &models.ExampleUpdateDTO{ExampleID: req.Msg.ExampleId, Name: req.Msg.Name}
	if err := s.exampleService.Update(dto, userID); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("error actualizando ejemplo: %v", err))
	}

	return connect.NewResponse(&pb.UpdateExampleResponse{}), nil
}

func (s *ExampleConnectServer) DeleteExampleByID(ctx context.Context, req *connect.Request[pb.DeleteExampleByIDRequest]) (*connect.Response[pb.DeleteExampleByIDResponse], error) {
	if req.Msg.ExampleId <= 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("example_id debe ser mayor a 0"))
	}

	userID, err := uuid.Parse(req.Msg.UserId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("user_id inválido"))
	}

	if err := s.exampleService.DeleteByID(req.Msg.ExampleId, userID); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("error eliminando ejemplo: %v", err))
	}

	return connect.NewResponse(&pb.DeleteExampleByIDResponse{}), nil
}

// ─────────────────────────────────────────────────────────────────────────────

func toProto(e models.Example) *pb.ExampleMessage {
	return &pb.ExampleMessage{
		ExampleId: e.ExampleID,
		Name:      e.Name,
		CreatedAt: e.CreatedAt.String(),
		UpdatedAt: e.UpdatedAt.String(),
		CreatedBy: e.CreatedBy.String(),
		UpdatedBy: e.UpdatedBy.String(),
	}
}
