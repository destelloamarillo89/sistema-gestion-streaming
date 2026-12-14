package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/destelloamarillo89/sistema-gestion-streaming/internal/analitica"
	"github.com/destelloamarillo89/sistema-gestion-streaming/internal/catalogo"
	"github.com/destelloamarillo89/sistema-gestion-streaming/internal/suscripciones"
	"github.com/destelloamarillo89/sistema-gestion-streaming/internal/usuarios"
)

// Servidor encapsula el estado del sistema y sincroniza el acceso concurrente.
type Servidor struct {
	mu          sync.RWMutex
	usuario     *usuarios.Usuario
	perfilAct   *usuarios.Perfil
	catalogo    catalogo.Catalogo
	suscripcion *suscripciones.Suscripcion
	analitica   analitica.RegistroAnalitico
	planes      map[suscripciones.NombrePlan]suscripciones.Plan
	reloj       func() time.Time
}

// NuevoServidor inicializa el servidor con catálogo y planes base y un reloj inyectable.
func NuevoServidor(cat catalogo.Catalogo, planes map[suscripciones.NombrePlan]suscripciones.Plan, reloj func() time.Time) *Servidor {
	if reloj == nil {
		reloj = func() time.Time { return time.Now().UTC() }
	}
	return &Servidor{
		catalogo:  cat,
		analitica: analitica.NuevoRegistroAnalitico(),
		planes:    planes,
		reloj:     reloj,
	}
}

// Router registra todos los servicios web JSON del sistema.
func (s *Servidor) Router() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("POST /api/usuarios", s.handleCrearUsuario)
	mux.HandleFunc("POST /api/usuarios/perfiles", s.handleAgregarPerfil)
	mux.HandleFunc("GET /api/catalogo", s.handleListarCatalogo)
	mux.HandleFunc("GET /api/catalogo/{id}", s.handleObtenerContenido)
	mux.HandleFunc("POST /api/suscripciones", s.handleContratarSuscripcion)
	mux.HandleFunc("POST /api/suscripciones/renovar", s.handleRenovarSuscripcion)
	mux.HandleFunc("POST /api/reproducciones", s.handleRegistrarReproduccion)
	mux.HandleFunc("POST /api/analitica/mi-lista", s.handleAgregarMiLista)
	mux.HandleFunc("GET /api/analitica/reportes", s.handleReportes)
	mux.HandleFunc("GET /{$}", s.handleInicio)

	return mux
}
func (s *Servidor) handleInicio(w http.ResponseWriter, _ *http.Request) {
	escribirJSON(w, http.StatusOK, map[string]any{
		"servicio": "Sistema de Gestión de Streaming Multimedia",
		"estado":   "activo",
		"endpoints": []string{
			"GET /health",
			"POST /api/usuarios",
			"POST /api/usuarios/perfiles",
			"GET /api/catalogo",
			"GET /api/catalogo/{id}",
			"POST /api/suscripciones",
			"POST /api/suscripciones/renovar",
			"POST /api/reproducciones",
			"POST /api/analitica/mi-lista",
			"GET /api/analitica/reportes",
		},
	})
}

type respuestaError struct {
	Error string `json:"error"`
}

func escribirJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (s *Servidor) handleHealth(w http.ResponseWriter, _ *http.Request) {
	escribirJSON(w, http.StatusOK, map[string]any{
		"estado":    "ok",
		"timestamp": s.reloj().Format(time.RFC3339),
	})
}

type crearUsuarioReq struct {
	Nombre string             `json:"nombre"`
	Correo string             `json:"correo"`
	Clave  string             `json:"clave"`
	Rol    usuarios.RolCuenta `json:"rol"`
}

func (s *Servidor) handleCrearUsuario(w http.ResponseWriter, r *http.Request) {
	var req crearUsuarioReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: "JSON inválido en la petición"})
		return
	}

	res := usuarios.NuevoUsuario(req.Nombre, req.Correo, req.Clave, req.Rol)
	if res.IsError() {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: res.Error().Error()})
		return
	}

	u := res.MustGet()
	s.mu.Lock()
	s.usuario = &u
	s.perfilAct = nil
	s.mu.Unlock()

	escribirJSON(w, http.StatusCreated, map[string]any{
		"id":     u.ID(),
		"nombre": u.Nombre(),
		"correo": u.Correo(),
		"rol":    u.Rol(),
		"activo": u.Activo(),
	})
}

type agregarPerfilReq struct {
	Nombre     string `json:"nombre"`
	EsInfantil bool   `json:"es_infantil"`
	EdadMaxima int    `json:"edad_maxima"`
	Activar    bool   `json:"activar"`
}

func (s *Servidor) handleAgregarPerfil(w http.ResponseWriter, r *http.Request) {
	var req agregarPerfilReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: "JSON inválido en la petición"})
		return
	}

	resPerfil := usuarios.NuevoPerfil(req.Nombre, req.EsInfantil, req.EdadMaxima)
	if resPerfil.IsError() {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: resPerfil.Error().Error()})
		return
	}
	perfil := resPerfil.MustGet()

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.usuario == nil {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: "no existe una cuenta de usuario registrada"})
		return
	}

	resUser := s.usuario.ConPerfilAgregado(perfil)
	if resUser.IsError() {
		escribirJSON(w, http.StatusConflict, respuestaError{Error: resUser.Error().Error()})
		return
	}

	uActual := resUser.MustGet()
	s.usuario = &uActual
	if req.Activar || s.perfilAct == nil {
		pCopia := perfil
		s.perfilAct = &pCopia
	}

	escribirJSON(w, http.StatusCreated, map[string]any{
		"id":          perfil.ID(),
		"nombre":      perfil.Nombre(),
		"es_infantil": perfil.EsInfantil(),
		"edad_maxima": perfil.EdadMaxima(),
	})
}

type contenidoDTO struct {
	ID          string                 `json:"id"`
	Titulo      string                 `json:"titulo"`
	Tipo        catalogo.TipoContenido `json:"tipo"`
	Genero      string                 `json:"genero"`
	Anio        int                    `json:"anio"`
	DuracionMin int                    `json:"duracion_min"`
	EdadMinima  int                    `json:"edad_minima"`
	Temporadas  int                    `json:"temporadas"`
	Etiquetas   []string               `json:"etiquetas"`
}

func aContenidoDTO(c catalogo.Contenido) contenidoDTO {
	return contenidoDTO{
		ID:          c.ID(),
		Titulo:      c.Titulo(),
		Tipo:        c.Tipo(),
		Genero:      c.Genero(),
		Anio:        c.Anio(),
		DuracionMin: c.DuracionMin(),
		EdadMinima:  c.EdadMinima(),
		Temporadas:  c.Temporadas(),
		Etiquetas:   c.Etiquetas(),
	}
}

func (s *Servidor) handleListarCatalogo(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var criterios []catalogo.CriterioFiltro

	if genero := strings.TrimSpace(q.Get("genero")); genero != "" {
		criterios = append(criterios, catalogo.FiltroGenero{Genero: genero})
	}
	if texto := strings.TrimSpace(q.Get("texto")); texto != "" {
		criterios = append(criterios, catalogo.FiltroTexto{Consulta: texto})
	}
	if edadStr := strings.TrimSpace(q.Get("edad_max")); edadStr != "" {
		edad, err := strconv.Atoi(edadStr)
		if err != nil || edad < 0 {
			escribirJSON(w, http.StatusBadRequest, respuestaError{Error: "parámetro edad_max inválido"})
			return
		}
		criterios = append(criterios, catalogo.FiltroEdadMaxima{EdadPermitida: edad})
	}

	// Lectura concurrente segura con RLock.
	s.mu.RLock()
	var encontrados []catalogo.Contenido
	if len(criterios) == 0 {
		encontrados = s.catalogo.Todos()
	} else {
		encontrados = s.catalogo.FiltrarPorCriterios(criterios)
	}
	s.mu.RUnlock()

	salida := make([]contenidoDTO, 0, len(encontrados))
	for _, item := range encontrados {
		salida = append(salida, aContenidoDTO(item))
	}
	escribirJSON(w, http.StatusOK, salida)
}

func (s *Servidor) handleObtenerContenido(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	s.mu.RLock()
	op := s.catalogo.BuscarPorID(id)
	s.mu.RUnlock()

	if op.IsAbsent() {
		escribirJSON(w, http.StatusNotFound, respuestaError{Error: catalogo.ErrContenidoNoHallado.Error()})
		return
	}
	escribirJSON(w, http.StatusOK, aContenidoDTO(op.MustGet()))
}

type contratarSuscripcionReq struct {
	Plan                suscripciones.NombrePlan `json:"plan"`
	DescuentoPorcentaje float64                  `json:"descuento_porcentaje"`
	IVAPorcentaje       float64                  `json:"iva_porcentaje"`
}

func (s *Servidor) handleContratarSuscripcion(w http.ResponseWriter, r *http.Request) {
	var req contratarSuscripcionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: "JSON inválido en la petición"})
		return
	}

	ahora := s.reloj()

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.usuario == nil {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: "debe registrar un usuario antes de contratar un plan"})
		return
	}

	plan, ok := s.planes[req.Plan]
	if !ok {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: suscripciones.ErrPlanInvalido.Error()})
		return
	}

	resSub := suscripciones.NuevaSuscripcion(s.usuario.ID(), plan, ahora)
	if resSub.IsError() {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: resSub.Error().Error()})
		return
	}
	nuevaSub := resSub.MustGet()

	politica := suscripciones.CobroEstandarConIVA{
		DescuentoPorcentaje: req.DescuentoPorcentaje,
		IVAPorcentaje:       req.IVAPorcentaje,
	}
	resFac := politica.CalcularFactura(nuevaSub, ahora)
	if resFac.IsError() {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: resFac.Error().Error()})
		return
	}

	s.suscripcion = &nuevaSub
	fac := resFac.MustGet()

	escribirJSON(w, http.StatusCreated, map[string]any{
		"suscripcion_id": nuevaSub.ID(),
		"plan":           nuevaSub.Plan().Nombre(),
		"vencimiento":    nuevaSub.Vencimiento().Format(time.RFC3339),
		"factura": map[string]any{
			"id":              fac.ID(),
			"subtotal_base":   fac.SubtotalBase(),
			"descuento_monto": fac.DescuentoMonto(),
			"impuesto_monto":  fac.ImpuestoMonto(),
			"total_pagar":     fac.TotalPagar(),
		},
	})
}

type renovarSuscripcionReq struct {
	Dias int `json:"dias"`
}

func (s *Servidor) handleRenovarSuscripcion(w http.ResponseWriter, r *http.Request) {
	var req renovarSuscripcionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: "JSON inválido en la petición"})
		return
	}
	if req.Dias <= 0 {
		req.Dias = 30
	}

	ahora := s.reloj()

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.suscripcion == nil {
		escribirJSON(w, http.StatusNotFound, respuestaError{Error: "no hay suscripción activa para renovar"})
		return
	}

	renovada := s.suscripcion.RenovarPorDias(req.Dias, ahora)
	s.suscripcion = &renovada

	escribirJSON(w, http.StatusOK, map[string]any{
		"suscripcion_id": renovada.ID(),
		"plan":           renovada.Plan().Nombre(),
		"vencimiento":    renovada.Vencimiento().Format(time.RFC3339),
	})
}

type registrarReproduccionReq struct {
	ContenidoID string  `json:"contenido_id"`
	ProgresoPct float64 `json:"progreso_pct"`
}

func (s *Servidor) handleRegistrarReproduccion(w http.ResponseWriter, r *http.Request) {
	var req registrarReproduccionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: "JSON inválido en la petición"})
		return
	}

	ahora := s.reloj()

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.perfilAct == nil {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: "no hay un perfil activo seleccionado"})
		return
	}

	op := s.catalogo.BuscarPorID(req.ContenidoID)
	if op.IsAbsent() {
		escribirJSON(w, http.StatusNotFound, respuestaError{Error: catalogo.ErrContenidoNoHallado.Error()})
		return
	}
	item := op.MustGet()

	// Verificación de control parental según edad máxima del perfil activo.
	if item.EdadMinima() > s.perfilAct.EdadMaxima() {
		escribirJSON(w, http.StatusForbidden, respuestaError{Error: "contenido restringido por control parental para el perfil activo"})
		return
	}

	planNombre := "SinPlan"
	monto := 0.0
	if s.suscripcion != nil {
		planNombre = string(s.suscripcion.Plan().Nombre())
		monto = s.suscripcion.Plan().PrecioMensual()
	}

	resEv := analitica.NuevoEventoReproduccion(
		s.perfilAct.ID(),
		item.ID(),
		item.Titulo(),
		item.Genero(),
		planNombre,
		monto,
		req.ProgresoPct,
		ahora,
	)
	if resEv.IsError() {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: resEv.Error().Error()})
		return
	}

	ev := resEv.MustGet()
	s.analitica = s.analitica.RegistrarEvento(ev)

	escribirJSON(w, http.StatusCreated, map[string]any{
		"evento_id":    ev.ID(),
		"contenido":    ev.Titulo(),
		"progreso_pct": ev.ProgresoPct(),
	})
}

type agregarMiListaReq struct {
	ContenidoID string `json:"contenido_id"`
}

func (s *Servidor) handleAgregarMiLista(w http.ResponseWriter, r *http.Request) {
	var req agregarMiListaReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: "JSON inválido en la petición"})
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.perfilAct == nil {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: "no hay un perfil activo seleccionado"})
		return
	}

	if s.catalogo.BuscarPorID(req.ContenidoID).IsAbsent() {
		escribirJSON(w, http.StatusNotFound, respuestaError{Error: catalogo.ErrContenidoNoHallado.Error()})
		return
	}

	resLista := s.analitica.AgregarAMiLista(s.perfilAct.ID(), req.ContenidoID)
	if resLista.IsError() {
		escribirJSON(w, http.StatusBadRequest, respuestaError{Error: resLista.Error().Error()})
		return
	}

	s.analitica = resLista.MustGet()
	lista := s.analitica.ObtenerMiLista(s.perfilAct.ID())

	escribirJSON(w, http.StatusOK, map[string]any{
		"perfil_id": s.perfilAct.ID(),
		"mi_lista":  lista,
	})
}

func (s *Servidor) handleReportes(w http.ResponseWriter, _ *http.Request) {
	ahora := s.reloj()

	s.mu.RLock()
	regCopia := s.analitica
	s.mu.RUnlock()

	generadores := []analitica.GeneradorReporte{
		analitica.ReporteTopContenidos{Limite: 5},
		analitica.ReporteGenerosPreferidos{},
		analitica.ReporteIngresosPorPlan{},
	}

	var reportes []analitica.ReporteEstadistico
	for _, gen := range generadores {
		res := regCopia.EjecutarReporte(gen, ahora)
		if res.IsOk() {
			reportes = append(reportes, res.MustGet())
		}
	}

	escribirJSON(w, http.StatusOK, map[string]any{
		"total_reportes": len(reportes),
		"reportes":       reportes,
	})
}
