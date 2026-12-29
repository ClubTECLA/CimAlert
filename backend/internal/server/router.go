package server

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"runtime/debug"
	"time"

	"github.com/ClubTECLA/cimalert/backend/internal/area"
	"github.com/ClubTECLA/cimalert/backend/internal/centro"
	"github.com/ClubTECLA/cimalert/backend/internal/comentario"
	"github.com/ClubTECLA/cimalert/backend/internal/denuncia"
	"github.com/ClubTECLA/cimalert/backend/internal/dependencia"
	"github.com/ClubTECLA/cimalert/backend/internal/httpapi"
	"github.com/ClubTECLA/cimalert/backend/internal/httperr"
	"github.com/ClubTECLA/cimalert/backend/internal/incidente"
	"github.com/ClubTECLA/cimalert/backend/internal/middleware"
	"github.com/ClubTECLA/cimalert/backend/internal/multimedia"
	"github.com/ClubTECLA/cimalert/backend/internal/realtime"
	"github.com/ClubTECLA/cimalert/backend/internal/reporte"
	"github.com/ClubTECLA/cimalert/backend/internal/riesgo"
	"github.com/ClubTECLA/cimalert/backend/internal/usuario"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	ginmiddleware "github.com/oapi-codegen/gin-middleware"
)

// maxRequestBodyBytes es el tamaño máximo del body en las rutas del contrato.
// Todas reciben JSON chico (el campo de texto más largo es de 500 caracteres),
// así que 1 MiB sobra.
const maxRequestBodyBytes = 1 << 20

// defaultMaxMultimediaBytes es el tamaño máximo del body al subir un archivo a
// un reporte: la foto más el multipart. Debe coincidir con el
// client_max_body_size de nginx para esa ruta.
const defaultMaxMultimediaBytes = 12 << 20

// rutaMultimedia es la ruta del contrato que recibe archivos y por eso no usa
// maxRequestBodyBytes.
const rutaMultimedia = "/v1/reportes/:reporteId/multimedia"

type routerConfig struct {
	maxMultimediaBytes int64
	rateLimitRafaga    int
	sesionRafaga       int
	sesionIntervalo    time.Duration
	docs               bool
	realtime           *realtime.Hub
}

// RouterOption ajusta NewRouter.
type RouterOption func(*routerConfig)

// WithMaxMultimediaBytes cambia el tamaño máximo del body al subir un archivo.
func WithMaxMultimediaBytes(n int64) RouterOption {
	return func(c *routerConfig) { c.maxMultimediaBytes = n }
}

// WithRateLimitRafaga cambia la ráfaga del límite por IP de las rutas de
// recuperación (por defecto middleware.RateLimitRafaga). Los tests de
// integración la suben porque cada uno hace varias peticiones desde la misma IP.
func WithRateLimitRafaga(n int) RouterOption {
	return func(c *routerConfig) { c.rateLimitRafaga = n }
}

// WithRateLimitSesion cambia el límite por IP de /v1/auth/login y
// /v1/auth/google (por defecto middleware.RateLimitSesionRafaga y
// middleware.RateLimitSesionIntervalo). Los tests de integración lo suben
// porque muchos inician sesión desde la misma IP.
func WithRateLimitSesion(rafaga int, intervalo time.Duration) RouterOption {
	return func(c *routerConfig) {
		c.sesionRafaga = rafaga
		c.sesionIntervalo = intervalo
	}
}

// WithDocs publica el contrato (/v1/openapi.json) y la documentación
// interactiva (/v1/docs). Sin esta opción no se montan, para que producción no
// exponga la API completa.
func WithDocs(habilitar bool) RouterOption {
	return func(c *routerConfig) { c.docs = habilitar }
}

// WithRealtime activa el endpoint SSE /v1/reportes/stream para empujar
// eventos de reportes en tiempo real a los frontends conectados.
func WithRealtime(hub *realtime.Hub) RouterOption {
	return func(c *routerConfig) { c.realtime = hub }
}

// Handlers son los handlers de cada funcionalidad que sirve el router.
type Handlers struct {
	Reportes     *reporte.Handler
	Incidentes   *incidente.Handler
	Comentarios  *comentario.Handler
	Usuarios     *usuario.Handler
	Multimedia   *multimedia.Handler
	Centros      *centro.Handler
	Areas        *area.Handler
	Riesgo       *riesgo.Handler
	Denuncias    *denuncia.Handler
	Dependencias *dependencia.Handler
}

// Cada funcionalidad llama Handler a su handler, y dos campos embebidos no
// pueden llamarse igual; con un alias por funcionalidad, cada campo toma el
// nombre del alias y los métodos se siguen promoviendo.
type (
	reportes     = reporte.Handler
	incidentes   = incidente.Handler
	comentarios  = comentario.Handler
	usuarios     = usuario.Handler
	multimedias  = multimedia.Handler
	centros      = centro.Handler
	areas        = area.Handler
	riesgos      = riesgo.Handler
	denuncias    = denuncia.Handler
	dependencias = dependencia.Handler
)

// api junta los handlers de cada funcionalidad en la interfaz que genera
// oapi-codegen. Si dos definen la misma operación, el método queda ambiguo
// y la assertion de abajo no compila.
type api struct {
	*reportes
	*incidentes
	*comentarios
	*usuarios
	*multimedias
	*centros
	*areas
	*riesgos
	*denuncias
	*dependencias
}

// Assertion en tiempo de compilación: si el contrato gana un endpoint y
// ninguna funcionalidad lo implementa, el build falla en vez de devolver un
// 404 en runtime.
var _ httpapi.StrictServerInterface = api{}

// NewRouter arma el *gin.Engine completo de la API: /health, las rutas del
// contrato bajo /v1 (con el middleware de auth) /v1/openapi.json y /v1/docs.
//
// New lo usa con los servicios de producción y los tests de integración con
// los suyos, así que ambos levantan exactamente el mismo router.
//
// estadoDe deja que middleware.Auth rechace los tokens de cuentas suspendidas y
// los emitidos antes de un cambio de contraseña, de rol o de una suspensión.
func NewRouter(h Handlers, jwtSecret string, estadoDe middleware.AuthStateFunc, opts ...RouterOption) *gin.Engine {
	cfg := routerConfig{
		maxMultimediaBytes: defaultMaxMultimediaBytes,
		rateLimitRafaga:    middleware.RateLimitRafaga,
		sesionRafaga:       middleware.RateLimitSesionRafaga,
		sesionIntervalo:    middleware.RateLimitSesionIntervalo,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	// Una sola tabla con las reglas de todos los errores que pueden devolver
	// los handlers.
	tabla := httperr.NewTabla(reporte.ReglasHTTP, incidente.ReglasHTTP, comentario.ReglasHTTP, usuario.ReglasHTTP, multimedia.ReglasHTTP, centro.ReglasHTTP, riesgo.ReglasHTTP, area.ReglasHTTP, denuncia.ReglasHTTP, dependencia.ReglasHTTP)

	// Registra acciones con el RequestLogger
	// El logger debe ser lo primero en utilizarse para que se registren los panics con su request_id
	r := gin.New()

	// c.ClientIP() (que usa el límite por IP) solo cree en X-Real-IP, que nginx
	// siempre sobrescribe, y solo si la conexión viene de una red privada (nginx
	// en Docker). X-Forwarded-For llega tal cual lo manda el cliente, así que no
	// se usa.
	r.RemoteIPHeaders = []string{"X-Real-IP"}
	if err := r.SetTrustedProxies([]string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "127.0.0.0/8"}); err != nil {
		slog.Error("error setting trusted proxies", "error", err)
		os.Exit(1)
	}

	r.Use(
		middleware.RequestLogger(),
		gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, rec any) {
			slog.ErrorContext(c.Request.Context(), "panic", slog.Any("panic", rec),
				slog.String("stack", string(debug.Stack())))
			c.AbortWithStatusJSON(http.StatusInternalServerError, httpapi.ErrorResponse{Message: "internal server error"})
		}),
	)

	// middleware.Auth agrega el userID al context.Context de la petición
	// (c.Request.WithContext), no a *gin.Context.
	//
	// Sin esta flag, (*gin.Context).Value() no consulta ese context.Context
	// oculto, así que UserIDFromContext siempre fallaría en los handlers strict
	// (reciben el *gin.Context como context.Context).
	r.ContextWithFallback = true

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Las rutas del contrato OpenAPI se montan bajo /v1. No llevan el prefijo
	// /api porque nginx lo quita antes de reenviar la petición.
	//
	// Los middlewares que se pasen aquí son gin.HandlerFunc y corren solo para
	// las rutas generadas, no para /health (es una ruta estática).
	//
	// Los manejadores de error por defecto de oapi-codegen responden {"msg": ...};
	// se reemplazan para que coincidan con ErrorResponse ({"message": ...}).
	strict := httpapi.NewStrictHandlerWithOptions(
		api{reportes: h.Reportes, incidentes: h.Incidentes, comentarios: h.Comentarios, usuarios: h.Usuarios, multimedias: h.Multimedia, centros: h.Centros, areas: h.Areas, riesgos: h.Riesgo, denuncias: h.Denuncias, dependencias: h.Dependencias},
		nil,
		httpapi.StrictGinServerOptions{
			RequestErrorHandlerFunc: func(c *gin.Context, err error) {
				httperr.ResponderConStatus(c, http.StatusBadRequest, err.Error())
			},
			HandlerErrorFunc: tabla.Responder,
			ResponseErrorHandlerFunc: func(c *gin.Context, err error) {
				httperr.ResponderConStatus(c, http.StatusInternalServerError, err.Error())
			},
		})

	swagger, err := httpapi.GetSwagger()
	if err != nil {
		slog.Error("error loading swagger spec", "error", err)
		os.Exit(1)
	}

	swagger.Servers = openapi3.Servers{{URL: "/v1"}}

	validator := ginmiddleware.OapiRequestValidatorWithOptions(swagger, &ginmiddleware.Options{
		Options: openapi3filter.Options{
			// Auth and roles are already checked by middleware.Auth/RequireRole.
			AuthenticationFunc: openapi3filter.NoopAuthenticationFunc,
		},
		ErrorHandler: func(c *gin.Context, message string, statusCode int) {
			httperr.ResponderConStatus(c, statusCode, message)
		},
	})

	httpapi.RegisterHandlersWithOptions(r, strict, httpapi.GinServerOptions{
		BaseURL: "/v1",
		ErrorHandler: func(c *gin.Context, err error, status int) {
			httperr.ResponderConStatus(c, status, err.Error())
		},
		Middlewares: []httpapi.MiddlewareFunc{
			middleware.Auth(jwtSecret, string(httpapi.BearerAuthScopes), estadoDe),
			middleware.RequireRole(string(httpapi.BearerAuthScopes)),
			// Límite por IP de recuperación de contraseña, para frenar la fuerza bruta de PINs entre cuentas.
			middleware.RateLimitPorIP(cfg.rateLimitRafaga, middleware.RateLimitIntervalo, "/v1/auth/recovery", "/v1/auth/recovery/verify", "/v1/auth/recovery/reset"),
			// Límite por IP de inicio de sesión (login, google y refresh), cada ruta con su propio contador.
			middleware.RateLimitPorIP(cfg.sesionRafaga, cfg.sesionIntervalo, "/v1/auth/google"),
			middleware.RateLimitPorIP(cfg.sesionRafaga, cfg.sesionIntervalo, "/v1/auth/login"),
			middleware.RateLimitPorIP(cfg.sesionRafaga, cfg.sesionIntervalo, "/v1/auth/refresh"),
			// Antes del validador, que lee el body completo para validarlo.
			middleware.BodyLimitFunc(func(c *gin.Context) int64 {
				if c.FullPath() == rutaMultimedia {
					return cfg.maxMultimediaBytes
				}
				return maxRequestBodyBytes
			}),
			httpapi.MiddlewareFunc(validator),
		},
	})

	if cfg.docs {
		// El contrato, servido desde el propio binario, para que web y móvil puedan
		// generar sus tipos contra la API que de verdad está corriendo.
		r.GET("/v1/openapi.json", func(c *gin.Context) {
			spec, err := httpapi.GetSpec()
			if err != nil {
				tabla.Responder(c, err)
				return
			}
			// Relativo a la URL del contrato (/v1/ o /api/v1/ tras nginx), para
			// que "Try it out" de Swagger UI llegue a las rutas reales.
			spec.Servers = openapi3.Servers{{URL: "."}}
			c.JSON(http.StatusOK, spec)
		})

		// Documentación interactiva del contrato; carga /v1/openapi.json.
		r.GET("/v1/docs", httpapi.ServeDocs)
	}

	// Endpoint SSE para eventos de reportes en tiempo real.
	// EventSource no soporta headers Authorization, así que el JWT viaja por
	// query param ?token=<jwt>. nginx no necesita configuración especial
	// (no es WebSocket), solo respetar X-Accel-Buffering: no del handler.

	if cfg.realtime != nil {
		tickets := realtime.NewTicketManager()

		// Middleware para que Auth reconozca esta ruta como protegida.
		// Las rutas generadas por OpenAPI normalmente reciben esta clave
		// automáticamente; esta ruta está registrada directamente en Gin.
		authScopes := string(httpapi.BearerAuthScopes)

		r.POST("/v1/reportes/stream-ticket",
			func(c *gin.Context) {
				c.Set(authScopes, []string{})
				c.Next()
			},
			middleware.Auth(jwtSecret, authScopes, estadoDe),
			middleware.RequireRole(authScopes),
			func(c *gin.Context) {
				userID, ok := middleware.UserIDFromContext(c.Request.Context())
				if !ok {
					c.JSON(http.StatusUnauthorized, gin.H{
						"message": "usuario no autenticado",
					})
					return
				}

				estado, err := estadoDe(c.Request.Context(), userID)
				if err != nil {
					slog.ErrorContext(c.Request.Context(), "error consultando el usuario para el ticket SSE", "error", err)
					c.JSON(http.StatusInternalServerError, gin.H{
						"message": "no se pudo generar el ticket",
					})
					return
				}

				ticket, err := tickets.Crear(userID, estado.SesionVersion)
				if err != nil {
					slog.Error("error generando ticket SSE", "error", err)
					c.JSON(http.StatusInternalServerError, gin.H{
						"message": "no se pudo generar el ticket",
					})
					return
				}

				c.JSON(http.StatusOK, gin.H{
					"ticket": ticket,
				})
			},
		)

		// Endpoint SSE: autentica mediante un ticket temporal de un solo uso.
		r.GET("/v1/reportes/stream", realtime.SSEHandler(cfg.realtime, tickets,
			func(ctx context.Context, userID uuid.UUID, sesionVersion int) bool {
				estado, err := estadoDe(ctx, userID)
				if err != nil {
					slog.ErrorContext(ctx, "error consultando el usuario del ticket SSE", "error", err)
					return false
				}
				return !estado.Suspendido && estado.SesionVersion == sesionVersion
			}))
	}

	return r
}
