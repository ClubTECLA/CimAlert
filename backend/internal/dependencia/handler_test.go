package dependencia

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/httpapi"
	"github.com/ClubTECLA/cimalert/backend/internal/middleware"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func strPtr(s string) *string {
	return &s
}

func newTestHandler() (*Handler, *fakeDependenciaStore) {
	store := newFakeDependenciaStore()
	return NewHandler(NewService(store)), store
}

func actorCtx(actorID uuid.UUID) context.Context {
	return middleware.ContextWithUserID(context.Background(), actorID)
}

func TestAsignarDependenciaUsuarioRespuestaConDependenciaID(t *testing.T) {
	h, store := newTestHandler()
	actorID := uuid.New()
	ctx := actorCtx(actorID)

	d, err := store.CreateDependenciaTx(ctx, CreateDependenciaTxParams{Nombre: "Dep A", ActorID: actorID})
	require.NoError(t, err)

	userID := uuid.New()
	store.usuarios[userID] = sqlc.User{ID: userID, Email: strPtr("usuario@test.com"), DependenciaID: nil}
	req := httpapi.AsignarDependenciaUsuarioRequestObject{
		UserId: userID,
		Body:   &httpapi.AsignarDependenciaUsuarioJSONRequestBody{DependenciaId: &d.ID},
	}

	rec := httptest.NewRecorder()
	resp, err := h.AsignarDependenciaUsuario(ctx, req)
	require.NoError(t, err)
	require.NoError(t, resp.VisitAsignarDependenciaUsuarioResponse(rec))

	require.Equal(t, http.StatusOK, rec.Code)
	var out httpapi.Usuario
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Equal(t, userID, out.Id)
	require.NotNil(t, out.DependenciaId, "dependencia_id debe venir poblado tras asignar")
	require.Equal(t, d.ID, *out.DependenciaId)
}

func TestDesasignarDependenciaUsuarioRespuestaSinDependenciaID(t *testing.T) {
	h, store := newTestHandler()
	actorID := uuid.New()
	ctx := actorCtx(actorID)

	d, err := store.CreateDependenciaTx(ctx, CreateDependenciaTxParams{Nombre: "Dep A", ActorID: actorID})
	require.NoError(t, err)

	userID := uuid.New()
	store.usuarios[userID] = sqlc.User{ID: userID, Email: strPtr("usuario@test.com"), DependenciaID: &d.ID}

	req := httpapi.DesasignarDependenciaUsuarioRequestObject{UserId: userID}

	rec := httptest.NewRecorder()
	resp, err := h.DesasignarDependenciaUsuario(ctx, req)
	require.NoError(t, err)
	require.NoError(t, resp.VisitDesasignarDependenciaUsuarioResponse(rec))

	require.Equal(t, http.StatusOK, rec.Code)
	var out httpapi.Usuario
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Equal(t, userID, out.Id)
	require.Nil(t, out.DependenciaId, "dependencia_id debe venir nulo tras desasignar")
}
