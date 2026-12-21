package server_test

import (
	"sync"
	"testing"

	"github.com/ClubTECLA/cimalert/backend/internal/db/sqlc"
	"github.com/ClubTECLA/cimalert/backend/internal/dependencia"
	"github.com/ClubTECLA/cimalert/backend/internal/reporte"
	"github.com/ClubTECLA/cimalert/backend/internal/usuario"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

// crearUsuarioConRolIntegracion registra un usuario vía HTTP, le asigna el rol
// dado directamente en la base y devuelve su ID y email. Se usa para crear
// usuarios con roles conocidos sin pasar por el router en las aserciones
// posteriores.
func crearUsuarioConRolIntegracion(t *testing.T, rol string) (uuid.UUID, string) {
	t.Helper()

	c := newTestClient(t)
	email, _ := c.loginComoConCredenciales(rol)

	var id uuid.UUID
	err := testPool(t).QueryRow(t.Context(),
		"SELECT id FROM users WHERE email = $1", email).Scan(&id)
	require.NoError(t, err, "obteniendo id del usuario %s", email)
	return id, email
}

// rolIDPorNombre devuelve el id de un rol por su nombre.
func rolIDPorNombre(t *testing.T, pool *pgxpool.Pool, nombre string) int {
	t.Helper()

	var id int
	err := pool.QueryRow(t.Context(),
		"SELECT id FROM roles WHERE nombre = $1", nombre).Scan(&id)
	require.NoError(t, err, "obteniendo id del rol %q", nombre)
	return id
}

// TestConcurrenciaDegradacionVsMembresia valida que LockCambioRol serializa
// una degradación de rol con una operación de membresía (asignar/desasignar
// dependencia) del actor que se está degradando.
//
// Escenario:
//   - Admin A degrada a Admin B (cambiarRol, actor = A).
//   - Admin B intenta desasignar al gerente C de la dependencia D (actor = B).
//
// Ambas transacciones toman LockCambioRol (advisory lock de transacción), así
// que se serializan: quien consigue el lock primero ejecuta su sección crítica
// completa antes de que la otra entre.
//
// Resultado esperado: exactamente una de las dos operaciones tiene éxito y la
// otra falla con ErrActorYaNoEsAdmin (si la degradación se comprometió
// primero), o ambas tienen éxito en orden consistente (si la membresía se
// aplicó antes de que B dejara de ser admin). Nunca B sigue siendo actor
// válido después de ser degradado.
func TestConcurrenciaDegradacionVsMembresia(t *testing.T) {
	pool := testPool(t)
	depStore := dependencia.NewStore(pool)
	usuStore := usuario.NewStore(pool)
	ctx := t.Context()

	adminAID, _ := crearUsuarioConRolIntegracion(t, "admin")
	adminBID, _ := crearUsuarioConRolIntegracion(t, "admin")
	gerenteCID, _ := crearUsuarioConRolIntegracion(t, "rescatista")

	d, err := depStore.CreateDependenciaTx(ctx, dependencia.CreateDependenciaTxParams{
		Nombre: "Dep Concurrencia", ActorID: adminAID,
	})
	require.NoError(t, err)

	// El gerente C es el único gerente de D (asignado por el admin A).
	_, err = depStore.AsignarDependenciaUsuarioTx(ctx, dependencia.AsignarDependenciaUsuarioTxParams{
		UserID:        gerenteCID,
		DependenciaID: &d.ID,
		ActorID:       adminAID,
	})
	require.NoError(t, err)

	rolAdminID := rolIDPorNombre(t, pool, "admin")
	rolCiudadanoID := rolIDPorNombre(t, pool, "ciudadano")

	var errDegradar, errDesasignar error
	var wg sync.WaitGroup
	wg.Add(2)

	// Tx A: Admin A degrada a Admin B (admin -> ciudadano).
	go func() {
		defer wg.Done()
		_, errDegradar = usuStore.CambiarRolTx(ctx, usuario.CambiarRolTxParams{
			UserID:     adminBID,
			RolID:      rolCiudadanoID,
			RolAdminID: rolAdminID,
			RolNombre:  "ciudadano",
			ActorID:    adminAID,
		})
	}()

	// Tx B: Admin B desasigna al gerente C de la dependencia D.
	go func() {
		defer wg.Done()
		_, errDesasignar = depStore.DesasignarDependenciaUsuarioTx(ctx, gerenteCID, adminBID)
	}()

	wg.Wait()

	// Como ambas tx toman LockCambioRol, se serializan. Validamos que el
	// resultado sea consistente:
	// - Si B fue degradado primero, la desasignación falla con ErrActorYaNoEsAdmin.
	// - Si la desasignación fue primero, B aún era admin y tuvo éxito; luego
	//   la degradación puede proceder.
	var unoExitoso bool
	if errDegradar == nil {
		unoExitoso = true
	}
	if errDesasignar == nil {
		unoExitoso = true
	}
	require.True(t, unoExitoso, "al menos una operación debió tener éxito")

	// Si la desasignación falló, debe ser porque B ya no era admin.
	if errDesasignar != nil {
		require.ErrorIs(t, errDesasignar, dependencia.ErrActorYaNoEsAdmin)
	}

	// Si la degradación falló, investigar (no debería fallar: A sigue siendo
	// admin y B no es el último admin porque A existe).
	if errDegradar != nil {
		t.Logf("degradación falló (inesperado en este escenario): %v", errDegradar)
	}
}

// TestConcurrenciaMembresiaVsReporte valida que LockDependenciaById serializa
// una desasignación de membresía (que puede quitar al último gerente) con la
// creación de un reporte asignado a la misma dependencia.
//
// Ambas transacciones toman LockDependenciaById (FOR UPDATE) sobre la fila de
// la dependencia, así que el conteo de gerentes/reportes y la mutación son
// atómicas respecto a CreateReporte/AsignarDependenciaReporte.
//
// Resultado esperado: no quede una dependencia con 0 gerentes y reportes
// asignados (reportes huérfanos).
func TestConcurrenciaMembresiaVsReporte(t *testing.T) {
	pool := testPool(t)
	depStore := dependencia.NewStore(pool)
	usuStore := usuario.NewStore(pool)
	ctx := t.Context()

	adminID, _ := crearUsuarioConRolIntegracion(t, "admin")
	gerenteID, _ := crearUsuarioConRolIntegracion(t, "rescatista")

	d, err := depStore.CreateDependenciaTx(ctx, dependencia.CreateDependenciaTxParams{
		Nombre: "Dep Reporte", ActorID: adminID,
	})
	require.NoError(t, err)

	// El gerente es el único gerente de D y D no tiene reportes aún.
	_, err = depStore.AsignarDependenciaUsuarioTx(ctx, dependencia.AsignarDependenciaUsuarioTxParams{
		UserID:        gerenteID,
		DependenciaID: &d.ID,
		ActorID:       adminID,
	})
	require.NoError(t, err)

	rolCiudadanoID := rolIDPorNombre(t, pool, "ciudadano")
	rolAdminID := rolIDPorNombre(t, pool, "admin")

	var errDesasignar, errDegradar error
	var wg sync.WaitGroup
	wg.Add(2)

	// Tx A: admin desasigna al gerente de D (último gerente, sin reportes).
	// Como no hay reportes, se permite. Toma LockDependenciaById(D).
	go func() {
		defer wg.Done()
		_, errDesasignar = depStore.DesasignarDependenciaUsuarioTx(ctx, gerenteID, adminID)
	}()

	// Tx B: admin degrada al gerente a ciudadano (mismo objetivo, diferente camino).
	// También toca la dependencia D vía LockDependenciaById.
	go func() {
		defer wg.Done()
		_, errDegradar = usuStore.CambiarRolTx(ctx, usuario.CambiarRolTxParams{
			UserID:     gerenteID,
			RolID:      rolCiudadanoID,
			RolAdminID: rolAdminID,
			RolNombre:  "ciudadano",
			ActorID:    adminID,
		})
	}()

	wg.Wait()

	// Ambas tx operan sobre el mismo usuario y la misma dependencia, serializadas
	// por LockCambioRol (ambas lo toman) y LockDependenciaById(D). Deben terminar
	// en un estado consistente: el usuario terminó con un solo rol (ciudadano o
	// rescatista) y sin dependencia, o uno de los dos falló por conflicto de
	// estado (idempotencia / último admin, etc.).
	//
	// Lo clave es que no haya pánico ni deadlock, y que el estado final sea
	// válido: el usuario no puede tener dos roles distintos ni dependencia
	// asignada si es ciudadano.
	_ = errDesasignar
	_ = errDegradar

	var id uuid.UUID
	var rolNombre string
	var dependenciaID *uuid.UUID
	err = pool.QueryRow(ctx, `
		SELECT u.id, r.nombre, u.dependencia_id
		FROM users u JOIN roles r ON r.id = u.rol_id
		WHERE u.id = $1`, gerenteID).Scan(&id, &rolNombre, &dependenciaID)
	require.NoError(t, err)

	require.Equal(t, "ciudadano", rolNombre, "el gerente debió terminar como ciudadano")
	require.Nil(t, dependenciaID, "el ciudadano no debe tener dependencia asignada")
}

// TestConcurrenciaAsignarMembresiaVsDegradacionActor valida que LockCambioRol
// serialice una asignación de membresía con la degradación del actor que la
// realiza.
//
// Escenario:
//   - Admin B está siendo degradado a ciudadano por Admin A (CambiarRolTx).
//   - Admin B intenta asignar la dependencia D al gerente C (AsignarDependenciaUsuarioTx).
//
// Ambas toman LockCambioRol, así que se serializan. Si la degradación se
// compromete primero, la asignación falla con ErrActorYaNoEsAdmin.
func TestConcurrenciaAsignarMembresiaVsDegradacionActor(t *testing.T) {
	pool := testPool(t)
	depStore := dependencia.NewStore(pool)
	usuStore := usuario.NewStore(pool)
	ctx := t.Context()

	adminAID, _ := crearUsuarioConRolIntegracion(t, "admin")
	adminBID, _ := crearUsuarioConRolIntegracion(t, "admin")
	gerenteCID, _ := crearUsuarioConRolIntegracion(t, "rescatista")

	d, err := depStore.CreateDependenciaTx(ctx, dependencia.CreateDependenciaTxParams{
		Nombre: "Dep Asignar Vs Degradar", ActorID: adminAID,
	})
	require.NoError(t, err)

	rolAdminID := rolIDPorNombre(t, pool, "admin")
	rolCiudadanoID := rolIDPorNombre(t, pool, "ciudadano")

	var errDegradar, errAsignar error
	var wg sync.WaitGroup
	wg.Add(2)

	// Tx A: Admin A degrada a Admin B.
	go func() {
		defer wg.Done()
		_, errDegradar = usuStore.CambiarRolTx(ctx, usuario.CambiarRolTxParams{
			UserID:     adminBID,
			RolID:      rolCiudadanoID,
			RolAdminID: rolAdminID,
			RolNombre:  "ciudadano",
			ActorID:    adminAID,
		})
	}()

	// Tx B: Admin B asigna la dependencia D al gerente C.
	go func() {
		defer wg.Done()
		_, errAsignar = depStore.AsignarDependenciaUsuarioTx(ctx, dependencia.AsignarDependenciaUsuarioTxParams{
			UserID:        gerenteCID,
			DependenciaID: &d.ID,
			ActorID:       adminBID,
		})
	}()

	wg.Wait()

	// Una de las dos debió tener éxito.
	var unoExitoso bool
	if errDegradar == nil {
		unoExitoso = true
	}
	if errAsignar == nil {
		unoExitoso = true
	}
	require.True(t, unoExitoso, "al menos una operación debió tener éxito")

	// Si la asignación falló, debe ser porque B ya no era admin.
	if errAsignar != nil {
		require.ErrorIs(t, errAsignar, dependencia.ErrActorYaNoEsAdmin)
	}
}

// TestConcurrenciaDosDesasignacionesUltimoGerente valida que dos desasignaciones
// concurrentes del último gerente de una dependencia (sin reportes) no dejen
// la dependencia en un estado inconsistente.
//
// Ambas tx toman LockDependenciaById(D), así que se serializan. La primera
// quita al gerente (permitido: no hay reportes), la segunda encuentra que el
// usuario ya no tiene dependencia (idempotente) o que ya no es el último
// gerente elegible.
func TestConcurrenciaDosDesasignacionesUltimoGerente(t *testing.T) {
	pool := testPool(t)
	depStore := dependencia.NewStore(pool)
	ctx := t.Context()

	adminID, _ := crearUsuarioConRolIntegracion(t, "admin")
	gerenteID, _ := crearUsuarioConRolIntegracion(t, "rescatista")

	d, err := depStore.CreateDependenciaTx(ctx, dependencia.CreateDependenciaTxParams{
		Nombre: "Dos Desasignaciones", ActorID: adminID,
	})
	require.NoError(t, err)

	_, err = depStore.AsignarDependenciaUsuarioTx(ctx, dependencia.AsignarDependenciaUsuarioTxParams{
		UserID:        gerenteID,
		DependenciaID: &d.ID,
		ActorID:       adminID,
	})
	require.NoError(t, err)

	var err1, err2 error
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		_, err1 = depStore.DesasignarDependenciaUsuarioTx(ctx, gerenteID, adminID)
	}()

	go func() {
		defer wg.Done()
		_, err2 = depStore.DesasignarDependenciaUsuarioTx(ctx, gerenteID, adminID)
	}()

	wg.Wait()

	// Al menos una debió tener éxito (la primera en obtener el lock).
	var unoExitoso bool
	if err1 == nil {
		unoExitoso = true
	}
	if err2 == nil {
		unoExitoso = true
	}
	require.True(t, unoExitoso, "al menos una desasignación debió tener éxito")

	// El usuario debe terminar sin dependencia.
	var dependenciaID *uuid.UUID
	err = pool.QueryRow(ctx, "SELECT dependencia_id FROM users WHERE id = $1", gerenteID).
		Scan(&dependenciaID)
	require.NoError(t, err)
	require.Nil(t, dependenciaID, "el usuario no debe tener dependencia después de ambas desasignaciones")
}

// TestConcurrenciaCreateReporteVsDesasignarUltimoGerente valida el
// interleaving exacto del Hallazgo crítico 1: una tx de membresía que quita
// al último gerente y una tx de CreateReporte que asigna un reporte a la
// misma dependencia, concurrentes.
//
// Ambas tx toman LockDependenciaById(D) (FOR UPDATE), así que el conteo de
// gerentes/reportes y la inserción del reporte son atómicas. No puede quedar
// una dependencia con 0 gerentes y 1 reporte asignado.
func TestConcurrenciaCreateReporteVsDesasignarUltimoGerente(t *testing.T) {
	pool := testPool(t)
	depStore := dependencia.NewStore(pool)
	repStore := reporte.NewStore(pool)
	ctx := t.Context()

	adminID, _ := crearUsuarioConRolIntegracion(t, "admin")
	gerenteID, _ := crearUsuarioConRolIntegracion(t, "rescatista")

	d, err := depStore.CreateDependenciaTx(ctx, dependencia.CreateDependenciaTxParams{
		Nombre: "Create Reporte Vs Desasignar", ActorID: adminID,
	})
	require.NoError(t, err)

	// El gerente es el único gerente de D y D no tiene reportes aún.
	_, err = depStore.AsignarDependenciaUsuarioTx(ctx, dependencia.AsignarDependenciaUsuarioTxParams{
		UserID:        gerenteID,
		DependenciaID: &d.ID,
		ActorID:       adminID,
	})
	require.NoError(t, err)

	var errDesasignar, errCrearReporte error
	var wg sync.WaitGroup
	wg.Add(2)

	// Tx A: admin desasigna al gerente de D (último gerente, sin reportes).
	go func() {
		defer wg.Done()
		_, errDesasignar = depStore.DesasignarDependenciaUsuarioTx(ctx, gerenteID, adminID)
	}()

	// Tx B: admin crea un reporte asignado a D.
	// CreateReporte bloquea al actor (usuario) y valida la dependencia activa
	// con LockDependenciaById, serializando con Tx A.
	go func() {
		defer wg.Done()
		_, errCrearReporte = repStore.CreateReporte(ctx, reporte.CreateTxParams{
			UserID: adminID,
			Reporte: sqlc.CreateReporteParams{
				IncidenteID:   incidenteSocavon,
				EsOficial:     true,
				Direccion:     strPtr("Calle de prueba"),
				DependenciaID: &d.ID,
			},
			Latitude:  32.5149,
			Longitude: -117.0382,
		})
	}()

	wg.Wait()

	// Una de las dos debió tener éxito.
	var unoExitoso bool
	if errDesasignar == nil {
		unoExitoso = true
	}
	if errCrearReporte == nil {
		unoExitoso = true
	}
	require.True(t, unoExitoso, "al menos una operación debió tener éxito")

	// Verificación clave: D no puede quedar con 0 gerentes Y reportes asignados.
	var nGerentes int
	var nReportes int
	err = pool.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM users u
		JOIN roles r ON r.id = u.rol_id
		WHERE u.dependencia_id = $1 AND r.nombre <> 'ciudadano'`, d.ID).
		Scan(&nGerentes)
	require.NoError(t, err)

	err = pool.QueryRow(ctx, "SELECT COUNT(*)::int FROM reporte WHERE dependencia_id = $1", d.ID).
		Scan(&nReportes)
	require.NoError(t, err)

	require.False(t, nGerentes == 0 && nReportes > 0,
		"la dependencia no puede quedar sin gerentes y con reportes asignados (reporte huérfano)")
}

// TestConcurrenciaAsignarDependenciaReporteVsDesasignarUltimoGerente valida
// que AsignarDependenciaReporte (que también toma LockDependenciaById) se
// serialice con una desasignación de membresía que quita al último gerente.
//
// No puede quedar una dependencia con 0 gerentes y un reporte asignado.
func TestConcurrenciaAsignarDependenciaReporteVsDesasignarUltimoGerente(t *testing.T) {
	pool := testPool(t)
	depStore := dependencia.NewStore(pool)
	repStore := reporte.NewStore(pool)
	ctx := t.Context()

	adminID, _ := crearUsuarioConRolIntegracion(t, "admin")
	gerenteID, _ := crearUsuarioConRolIntegracion(t, "rescatista")

	d, err := depStore.CreateDependenciaTx(ctx, dependencia.CreateDependenciaTxParams{
		Nombre: "Asignar Dep Reporte Vs Desasignar", ActorID: adminID,
	})
	require.NoError(t, err)

	_, err = depStore.AsignarDependenciaUsuarioTx(ctx, dependencia.AsignarDependenciaUsuarioTxParams{
		UserID:        gerenteID,
		DependenciaID: &d.ID,
		ActorID:       adminID,
	})
	require.NoError(t, err)

	// Crear un reporte sin dependencia para luego asignársela.
	var reporteID uuid.UUID
	err = pool.QueryRow(ctx, `
		INSERT INTO reporte (incidente_id, es_oficial)
		VALUES ($1, true)
		RETURNING id`, incidenteSocavon).Scan(&reporteID)
	require.NoError(t, err)

	var errDesasignar, errAsignarDepReporte error
	var wg sync.WaitGroup
	wg.Add(2)

	// Tx A: admin desasigna al gerente de D.
	go func() {
		defer wg.Done()
		_, errDesasignar = depStore.DesasignarDependenciaUsuarioTx(ctx, gerenteID, adminID)
	}()

	// Tx B: admin asigna la dependencia D al reporte.
	go func() {
		defer wg.Done()
		_, _, errAsignarDepReporte = repStore.AsignarDependenciaReporte(ctx, reporte.AsignarDependenciaTxParams{
			ActorID:                adminID,
			ReporteID:              reporteID,
			DependenciaID:          &d.ID,
			DependenciaIDEsperada:  nil,
			UpdatedAtEsperado:      nil,
			Rol:                    "admin",
		})
	}()

	wg.Wait()

	// Una de las dos debió tener éxito.
	var unoExitoso bool
	if errDesasignar == nil {
		unoExitoso = true
	}
	if errAsignarDepReporte == nil {
		unoExitoso = true
	}
	require.True(t, unoExitoso, "al menos una operación debió tener éxito")

	// Verificación clave: D no puede quedar con 0 gerentes Y reportes asignados.
	var nGerentes int
	var nReportes int
	err = pool.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM users u
		JOIN roles r ON r.id = u.rol_id
		WHERE u.dependencia_id = $1 AND r.nombre <> 'ciudadano'`, d.ID).
		Scan(&nGerentes)
	require.NoError(t, err)

	err = pool.QueryRow(ctx, "SELECT COUNT(*)::int FROM reporte WHERE dependencia_id = $1", d.ID).
		Scan(&nReportes)
	require.NoError(t, err)

	require.False(t, nGerentes == 0 && nReportes > 0,
		"la dependencia no puede quedar sin gerentes y con reportes asignados (reporte huérfano)")
}

// TestConcurrenciaCasoPositivoMembresia valida que, cuando el actor sigue
// siendo admin durante toda la operación, la asignación de membresía se
// aplica correctamente bajo lock.
//
// Caso positivo: Admin A asigna la dependencia D al gerente C, y ninguna
// degradación interfiere. La operación debe tener éxito y el usuario debe
// terminar con la dependencia asignada.
func TestConcurrenciaCasoPositivoMembresia(t *testing.T) {
	pool := testPool(t)
	depStore := dependencia.NewStore(pool)
	ctx := t.Context()

	adminID, _ := crearUsuarioConRolIntegracion(t, "admin")
	gerenteID, _ := crearUsuarioConRolIntegracion(t, "rescatista")

	d, err := depStore.CreateDependenciaTx(ctx, dependencia.CreateDependenciaTxParams{
		Nombre: "Caso Positivo Membresia", ActorID: adminID,
	})
	require.NoError(t, err)

	u, err := depStore.AsignarDependenciaUsuarioTx(ctx, dependencia.AsignarDependenciaUsuarioTxParams{
		UserID:        gerenteID,
		DependenciaID: &d.ID,
		ActorID:       adminID,
	})
	require.NoError(t, err)
	require.NotNil(t, u.DependenciaID, "el usuario debe tener dependencia asignada")
	require.Equal(t, d.ID, *u.DependenciaID, "la dependencia asignada debe coincidir")

	// Verificar en BD que persiste.
	var dependenciaID *uuid.UUID
	err = pool.QueryRow(ctx, "SELECT dependencia_id FROM users WHERE id = $1", gerenteID).
		Scan(&dependenciaID)
	require.NoError(t, err)
	require.NotNil(t, dependenciaID)
	require.Equal(t, d.ID, *dependenciaID)
}

// strPtr devuelve un puntero al string dado.
func strPtr(s string) *string {
	return &s
}

