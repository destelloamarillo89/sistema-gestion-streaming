package analitica

import (
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/samber/mo"
)

// Errores explícitos del dominio de reproducción, historial y analítica.
var (
	ErrPerfilVacio          = errors.New("el identificador del perfil no puede estar vacío")
	ErrContenidoVacio       = errors.New("el identificador del contenido no puede estar vacío")
	ErrProgresoFueraRango   = errors.New("el porcentaje de progreso debe estar entre 0 y 100")
	ErrCalificacionRango    = errors.New("la calificación debe estar entre 1 y 5 estrellas")
	ErrSinEventosAnaliticos = errors.New("no existen eventos registrados para generar el reporte")
)

// EventoReproduccion encapsula el registro de visualización de un contenido por un perfil.
type EventoReproduccion struct {
	id          string
	perfilID    string
	contenidoID string
	titulo      string
	genero      string
	planNombre  string
	montoPagado float64
	progresoPct float64
	fecha       time.Time
}

// NuevoEventoReproduccion construye y valida un evento de reproducción de forma pura.
func NuevoEventoReproduccion(
	perfilID string,
	contenidoID string,
	titulo string,
	genero string,
	planNombre string,
	montoPagado float64,
	progresoPct float64,
	fecha time.Time,
) mo.Result[EventoReproduccion] {
	if strings.TrimSpace(perfilID) == "" {
		return mo.Err[EventoReproduccion](ErrPerfilVacio)
	}
	if strings.TrimSpace(contenidoID) == "" {
		return mo.Err[EventoReproduccion](ErrContenidoVacio)
	}
	if progresoPct < 0 || progresoPct > 100 {
		return mo.Err[EventoReproduccion](ErrProgresoFueraRango)
	}
	montoEfectivo := montoPagado
	if montoEfectivo < 0 {
		montoEfectivo = 0
	}

	return mo.Ok(EventoReproduccion{
		id:          uuid.NewString(),
		perfilID:    perfilID,
		contenidoID: contenidoID,
		titulo:      strings.TrimSpace(titulo),
		genero:      strings.TrimSpace(genero),
		planNombre:  strings.TrimSpace(planNombre),
		montoPagado: montoEfectivo,
		progresoPct: progresoPct,
		fecha:       fecha.UTC(),
	})
}

func (e EventoReproduccion) ID() string           { return e.id }
func (e EventoReproduccion) PerfilID() string     { return e.perfilID }
func (e EventoReproduccion) ContenidoID() string  { return e.contenidoID }
func (e EventoReproduccion) Titulo() string       { return e.titulo }
func (e EventoReproduccion) Genero() string       { return e.genero }
func (e EventoReproduccion) PlanNombre() string   { return e.planNombre }
func (e EventoReproduccion) MontoPagado() float64 { return e.montoPagado }
func (e EventoReproduccion) ProgresoPct() float64 { return e.progresoPct }
func (e EventoReproduccion) Fecha() time.Time     { return e.fecha }

// Calificacion representa la puntuación de un perfil hacia un contenido.
type Calificacion struct {
	id          string
	perfilID    string
	contenidoID string
	estrellas   int
}

// NuevaCalificacion valida una puntuación entre 1 y 5.
func NuevaCalificacion(perfilID, contenidoID string, estrellas int) mo.Result[Calificacion] {
	if strings.TrimSpace(perfilID) == "" {
		return mo.Err[Calificacion](ErrPerfilVacio)
	}
	if strings.TrimSpace(contenidoID) == "" {
		return mo.Err[Calificacion](ErrContenidoVacio)
	}
	if estrellas < 1 || estrellas > 5 {
		return mo.Err[Calificacion](ErrCalificacionRango)
	}

	return mo.Ok(Calificacion{
		id:          uuid.NewString(),
		perfilID:    perfilID,
		contenidoID: contenidoID,
		estrellas:   estrellas,
	})
}

func (c Calificacion) ID() string          { return c.id }
func (c Calificacion) PerfilID() string    { return c.perfilID }
func (c Calificacion) ContenidoID() string { return c.contenidoID }
func (c Calificacion) Estrellas() int      { return c.estrellas }

// MetricaElemento representa una fila resumida de un reporte estadístico.
type MetricaElemento struct {
	Clave string  `json:"clave"`
	Valor float64 `json:"valor"`
}

// ReporteEstadistico encapsula el resultado de una métrica gerencial.
type ReporteEstadistico struct {
	Titulo     string            `json:"titulo"`
	GeneradoEn time.Time         `json:"generado_en"`
	Resultados []MetricaElemento `json:"resultados"`
}

// GeneradorReporte define el contrato polimórfico para distintos reportes analíticos.
type GeneradorReporte interface {
	Generar(eventos []EventoReproduccion, ahora time.Time) mo.Result[ReporteEstadistico]
}

// ReporteTopContenidos calcula los contenidos con mayor número de reproducciones.
type ReporteTopContenidos struct {
	Limite int
}

func (r ReporteTopContenidos) Generar(eventos []EventoReproduccion, ahora time.Time) mo.Result[ReporteEstadistico] {
	if len(eventos) == 0 {
		return mo.Err[ReporteEstadistico](ErrSinEventosAnaliticos)
	}

	// Agrupamos eventos por título del contenido usando samber/lo.
	agrupados := lo.GroupBy(eventos, func(ev EventoReproduccion) string {
		return ev.titulo
	})

	metricas := make([]MetricaElemento, 0, len(agrupados))
	for titulo, lista := range agrupados {
		metricas = append(metricas, MetricaElemento{
			Clave: titulo,
			Valor: float64(len(lista)),
		})
	}

	sort.Slice(metricas, func(i, j int) bool {
		return metricas[i].Valor > metricas[j].Valor
	})

	limite := r.Limite
	if limite <= 0 || limite > len(metricas) {
		limite = len(metricas)
	}

	return mo.Ok(ReporteEstadistico{
		Titulo:     "Top Contenidos Más Vistos",
		GeneradoEn: ahora.UTC(),
		Resultados: metricas[:limite],
	})
}

// ReporteGenerosPreferidos calcula el tiempo/progreso acumulado por género.
type ReporteGenerosPreferidos struct{}

func (r ReporteGenerosPreferidos) Generar(eventos []EventoReproduccion, ahora time.Time) mo.Result[ReporteEstadistico] {
	if len(eventos) == 0 {
		return mo.Err[ReporteEstadistico](ErrSinEventosAnaliticos)
	}

	agrupados := lo.GroupBy(eventos, func(ev EventoReproduccion) string {
		return ev.genero
	})

	metricas := make([]MetricaElemento, 0, len(agrupados))
	for genero, lista := range agrupados {
		// Reducimos la colección de eventos de cada género sumando su porcentaje de avance.
		totalAvance := lo.Reduce(lista, func(acc float64, ev EventoReproduccion, _ int) float64 {
			return acc + ev.progresoPct
		}, 0.0)

		metricas = append(metricas, MetricaElemento{
			Clave: genero,
			Valor: totalAvance,
		})
	}

	sort.Slice(metricas, func(i, j int) bool {
		return metricas[i].Valor > metricas[j].Valor
	})

	return mo.Ok(ReporteEstadistico{
		Titulo:     "Géneros Preferidos (Acumulado de Visualización)",
		GeneradoEn: ahora.UTC(),
		Resultados: metricas,
	})
}

// ReporteIngresosPorPlan agrega los ingresos registrados por tipo de plan.
type ReporteIngresosPorPlan struct{}

func (r ReporteIngresosPorPlan) Generar(eventos []EventoReproduccion, ahora time.Time) mo.Result[ReporteEstadistico] {
	if len(eventos) == 0 {
		return mo.Err[ReporteEstadistico](ErrSinEventosAnaliticos)
	}

	agrupados := lo.GroupBy(eventos, func(ev EventoReproduccion) string {
		return ev.planNombre
	})

	metricas := make([]MetricaElemento, 0, len(agrupados))
	for plan, lista := range agrupados {
		totalIngresos := lo.Reduce(lista, func(acc float64, ev EventoReproduccion, _ int) float64 {
			return acc + ev.montoPagado
		}, 0.0)

		metricas = append(metricas, MetricaElemento{
			Clave: plan,
			Valor: totalIngresos,
		})
	}

	sort.Slice(metricas, func(i, j int) bool {
		return metricas[i].Valor > metricas[j].Valor
	})

	return mo.Ok(ReporteEstadistico{
		Titulo:     "Ingresos por Tipo de Plan",
		GeneradoEn: ahora.UTC(),
		Resultados: metricas,
	})
}

// RegistroAnalitico encapsula historial, "Mi Lista" y calificaciones de forma inmutable.
type RegistroAnalitico struct {
	historial      []EventoReproduccion
	miListaPorPerf map[string][]string
	calificaciones []Calificacion
}

func NuevoRegistroAnalitico() RegistroAnalitico {
	return RegistroAnalitico{
		historial:      []EventoReproduccion{},
		miListaPorPerf: map[string][]string{},
		calificaciones: []Calificacion{},
	}
}

func (reg RegistroAnalitico) Historial() []EventoReproduccion {
	return append([]EventoReproduccion(nil), reg.historial...)
}

func (reg RegistroAnalitico) Calificaciones() []Calificacion {
	return append([]Calificacion(nil), reg.calificaciones...)
}

// RegistrarEvento retorna un nuevo RegistroAnalitico con el evento añadido.
func (reg RegistroAnalitico) RegistrarEvento(ev EventoReproduccion) RegistroAnalitico {
	nuevoHistorial := make([]EventoReproduccion, 0, len(reg.historial)+1)
	nuevoHistorial = append(nuevoHistorial, reg.historial...)
	nuevoHistorial = append(nuevoHistorial, ev)

	copiaMapa := clonarMapaListas(reg.miListaPorPerf)
	return RegistroAnalitico{
		historial:      nuevoHistorial,
		miListaPorPerf: copiaMapa,
		calificaciones: append([]Calificacion(nil), reg.calificaciones...),
	}
}

// AgregarAMiLista agrega un ID de contenido a "Mi Lista" del perfil sin mutar el mapa original.
func (reg RegistroAnalitico) AgregarAMiLista(perfilID, contenidoID string) mo.Result[RegistroAnalitico] {
	if strings.TrimSpace(perfilID) == "" {
		return mo.Err[RegistroAnalitico](ErrPerfilVacio)
	}
	if strings.TrimSpace(contenidoID) == "" {
		return mo.Err[RegistroAnalitico](ErrContenidoVacio)
	}

	copiaMapa := clonarMapaListas(reg.miListaPorPerf)
	actuales := copiaMapa[perfilID]

	if !lo.Contains(actuales, contenidoID) {
		copiaMapa[perfilID] = append(append([]string(nil), actuales...), contenidoID)
	}

	return mo.Ok(RegistroAnalitico{
		historial:      append([]EventoReproduccion(nil), reg.historial...),
		miListaPorPerf: copiaMapa,
		calificaciones: append([]Calificacion(nil), reg.calificaciones...),
	})
}

// ObtenerMiLista retorna una copia segura de los IDs guardados por el perfil.
func (reg RegistroAnalitico) ObtenerMiLista(perfilID string) []string {
	lista, ok := reg.miListaPorPerf[perfilID]
	if !ok {
		return []string{}
	}
	return append([]string(nil), lista...)
}

// AgregarCalificacion retorna un nuevo RegistroAnalitico con la calificación registrada.
func (reg RegistroAnalitico) AgregarCalificacion(cal Calificacion) RegistroAnalitico {
	nuevasCal := make([]Calificacion, 0, len(reg.calificaciones)+1)
	nuevasCal = append(nuevasCal, reg.calificaciones...)
	nuevasCal = append(nuevasCal, cal)

	return RegistroAnalitico{
		historial:      append([]EventoReproduccion(nil), reg.historial...),
		miListaPorPerf: clonarMapaListas(reg.miListaPorPerf),
		calificaciones: nuevasCal,
	}
}

// EjecutarReporte aplica polimórficamente cualquier implementación de GeneradorReporte.
func (reg RegistroAnalitico) EjecutarReporte(gen GeneradorReporte, ahora time.Time) mo.Result[ReporteEstadistico] {
	return gen.Generar(reg.historial, ahora)
}

func clonarMapaListas(origen map[string][]string) map[string][]string {
	destino := make(map[string][]string, len(origen))
	for k, v := range origen {
		destino[k] = append([]string(nil), v...)
	}
	return destino
}
