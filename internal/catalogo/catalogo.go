package catalogo

import (
	"errors"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/samber/mo"
)

// Errores explícitos del dominio de catálogo multimedia.
var (
	ErrTituloVacio        = errors.New("el título del contenido no puede estar vacío")
	ErrTipoInvalido       = errors.New("tipo de contenido inválido (use 'Pelicula', 'Serie' o 'Documental')")
	ErrGeneroVacio        = errors.New("debe especificar al menos un género principal")
	ErrAnioInvalido       = errors.New("el año de lanzamiento no es válido")
	ErrDuracionInvalida   = errors.New("la duración en minutos debe ser mayor a 0")
	ErrEdadMinimaInvalida = errors.New("la restricción de edad mínima no puede ser negativa")
	ErrContenidoNoHallado = errors.New("no se encontró el contenido solicitado en el catálogo")
)

// TipoContenido define los formatos soportados en el catálogo.
type TipoContenido string

const (
	TipoPelicula   TipoContenido = "Pelicula"
	TipoSerie      TipoContenido = "Serie"
	TipoDocumental TipoContenido = "Documental"
)

// Contenido encapsula los metadatos de un título disponible en la plataforma.
type Contenido struct {
	id          string
	titulo      string
	tipo        TipoContenido
	genero      string
	anio        int
	duracionMin int
	edadMinima  int
	etiquetas   []string
	temporadas  int // Aplica principalmente para series; 1 por defecto en películas/documentales.
}

// NuevoContenido construye y valida una entidad Contenido de forma pura.
func NuevoContenido(
	titulo string,
	tipo TipoContenido,
	genero string,
	anio int,
	duracionMin int,
	edadMinima int,
	etiquetas []string,
	temporadas int,
) mo.Result[Contenido] {
	tituloLimpio := strings.TrimSpace(titulo)
	generoLimpio := strings.TrimSpace(genero)

	if tituloLimpio == "" {
		return mo.Err[Contenido](ErrTituloVacio)
	}
	if tipo != TipoPelicula && tipo != TipoSerie && tipo != TipoDocumental {
		return mo.Err[Contenido](ErrTipoInvalido)
	}
	if generoLimpio == "" {
		return mo.Err[Contenido](ErrGeneroVacio)
	}
	if anio < 1888 || anio > 2100 {
		return mo.Err[Contenido](ErrAnioInvalido)
	}
	if duracionMin <= 0 {
		return mo.Err[Contenido](ErrDuracionInvalida)
	}
	if edadMinima < 0 {
		return mo.Err[Contenido](ErrEdadMinimaInvalida)
	}

	tempEfectivas := temporadas
	if tipo != TipoSerie || tempEfectivas <= 0 {
		tempEfectivas = 1
	}

	// Copiamos etiquetas limpias para evitar compartir slices mutables externamente.
	etiquetasLimpias := lo.FilterMap(etiquetas, func(tag string, _ int) (string, bool) {
		t := strings.TrimSpace(tag)
		return t, t != ""
	})

	return mo.Ok(Contenido{
		id:          uuid.NewString(),
		titulo:      tituloLimpio,
		tipo:        tipo,
		genero:      generoLimpio,
		anio:        anio,
		duracionMin: duracionMin,
		edadMinima:  edadMinima,
		etiquetas:   etiquetasLimpias,
		temporadas:  tempEfectivas,
	})
}

func (c Contenido) ID() string          { return c.id }
func (c Contenido) Titulo() string      { return c.titulo }
func (c Contenido) Tipo() TipoContenido { return c.tipo }
func (c Contenido) Genero() string      { return c.genero }
func (c Contenido) Anio() int           { return c.anio }
func (c Contenido) DuracionMin() int    { return c.duracionMin }
func (c Contenido) EdadMinima() int     { return c.edadMinima }
func (c Contenido) Temporadas() int     { return c.temporadas }
func (c Contenido) Etiquetas() []string { return append([]string(nil), c.etiquetas...) }

// ConDuracionActualizada retorna una copia inmutable de Contenido con nueva duración.
func (c Contenido) ConDuracionActualizada(nuevaDuracion int) mo.Result[Contenido] {
	if nuevaDuracion <= 0 {
		return mo.Err[Contenido](ErrDuracionInvalida)
	}
	copia := c
	copia.duracionMin = nuevaDuracion
	return mo.Ok(copia)
}

// CriterioFiltro define el contrato polimórfico para filtrar ítems del catálogo.
type CriterioFiltro interface {
	Cumple(item Contenido) bool
}

// FiltroEdadMaxima permite restringir contenidos según la edad permitida del perfil activo.
type FiltroEdadMaxima struct {
	EdadPermitida int
}

func (f FiltroEdadMaxima) Cumple(item Contenido) bool {
	return item.edadMinima <= f.EdadPermitida
}

// FiltroGenero filtra contenidos por género exacto (ignorando mayúsculas/minúsculas).
type FiltroGenero struct {
	Genero string
}

func (f FiltroGenero) Cumple(item Contenido) bool {
	return strings.EqualFold(item.genero, strings.TrimSpace(f.Genero))
}

// FiltroTexto filtra por coincidencia parcial en título o etiquetas.
type FiltroTexto struct {
	Consulta string
}

func (f FiltroTexto) Cumple(item Contenido) bool {
	q := strings.ToLower(strings.TrimSpace(f.Consulta))
	if q == "" {
		return true
	}
	if strings.Contains(strings.ToLower(item.titulo), q) {
		return true
	}
	return lo.SomeBy(item.etiquetas, func(tag string) bool {
		return strings.Contains(strings.ToLower(tag), q)
	})
}

// Catalogo encapsula la colección de contenidos y expone consultas puras.
type Catalogo struct {
	items []Contenido
}

func NuevoCatalogo(iniciales []Contenido) Catalogo {
	return Catalogo{
		items: append([]Contenido(nil), iniciales...),
	}
}

func (cat Catalogo) Todos() []Contenido {
	return append([]Contenido(nil), cat.items...)
}

// Agregar retorna un nuevo Catalogo con el título añadido sin mutar el original.
func (cat Catalogo) Agregar(nuevo Contenido) Catalogo {
	actualizados := make([]Contenido, 0, len(cat.items)+1)
	actualizados = append(actualizados, cat.items...)
	actualizados = append(actualizados, nuevo)
	return Catalogo{items: actualizados}
}

// FiltrarPorCriterios aplica múltiples criterios polimórficos de forma encadenada e inmutable.
func (cat Catalogo) FiltrarPorCriterios(criterios []CriterioFiltro) []Contenido {
	resultado := lo.Filter(cat.items, func(item Contenido, _ int) bool {
		// Todos los criterios deben cumplirse para incluir el contenido.
		return lo.EveryBy(criterios, func(criterio CriterioFiltro) bool {
			return criterio.Cumple(item)
		})
	})

	// Ordenamos una copia por año descendente sin alterar el slice original del catálogo.
	ordenado := append([]Contenido(nil), resultado...)
	sort.Slice(ordenado, func(i, j int) bool {
		return ordenado[i].anio > ordenado[j].anio
	})
	return ordenado
}

// BuscarPorID devuelve un mo.Option[Contenido] evitando punteros nil.
func (cat Catalogo) BuscarPorID(id string) mo.Option[Contenido] {
	encontrado, ok := lo.Find(cat.items, func(item Contenido) bool {
		return item.id == id
	})
	if !ok {
		return mo.None[Contenido]()
	}
	return mo.Some(encontrado)
}
