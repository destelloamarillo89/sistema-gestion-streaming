package suscripciones

import (
	"errors"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/samber/mo"
)

// Errores explícitos de suscripciones y facturación.
var (
	ErrPlanInvalido        = errors.New("plan de suscripción no válido (use 'Basico', 'Estandar' o 'Premium')")
	ErrPrecioInvalido      = errors.New("el precio base debe ser mayor a 0")
	ErrPorcentajeDescuento = errors.New("el descuento debe estar entre 0 y 100")
	ErrIVAInvalido         = errors.New("el porcentaje de IVA no puede ser negativo")
	ErrSuscripcionVencida  = errors.New("la suscripción está vencida o inactiva")
	ErrFacturaInvalida     = errors.New("los datos de facturación no son válidos")
)

// NombrePlan identifica los niveles comerciales de la plataforma.
type NombrePlan string

const (
	PlanBasico   NombrePlan = "Basico"
	PlanEstandar NombrePlan = "Estandar"
	PlanPremium  NombrePlan = "Premium"
)

// Plan encapsula las reglas y límites de un nivel de suscripción.
type Plan struct {
	nombre        NombrePlan
	precioMensual float64
	maxPerfiles   int
	calidadMaxima string
}

// NuevoPlan crea un Plan validando parámetros comerciales.
func NuevoPlan(nombre NombrePlan, precioMensual float64, maxPerfiles int, calidadMaxima string) mo.Result[Plan] {
	if nombre != PlanBasico && nombre != PlanEstandar && nombre != PlanPremium {
		return mo.Err[Plan](ErrPlanInvalido)
	}
	if precioMensual <= 0 {
		return mo.Err[Plan](ErrPrecioInvalido)
	}
	if maxPerfiles <= 0 {
		maxPerfiles = 1
	}
	calidadLimpia := strings.TrimSpace(calidadMaxima)
	if calidadLimpia == "" {
		calidadLimpia = "HD"
	}

	return mo.Ok(Plan{
		nombre:        nombre,
		precioMensual: redondearDosDecimales(precioMensual),
		maxPerfiles:   maxPerfiles,
		calidadMaxima: calidadLimpia,
	})
}

func (p Plan) Nombre() NombrePlan     { return p.nombre }
func (p Plan) PrecioMensual() float64 { return p.precioMensual }
func (p Plan) MaxPerfiles() int       { return p.maxPerfiles }
func (p Plan) CalidadMaxima() string  { return p.calidadMaxima }

// Suscripcion vincula una cuenta de usuario con un plan y un periodo de vigencia.
type Suscripcion struct {
	id          string
	usuarioID   string
	plan        Plan
	inicio      time.Time
	vencimiento time.Time
	activa      bool
}

// NuevaSuscripcion genera una suscripción de 30 días a partir de la fecha de inicio.
func NuevaSuscripcion(usuarioID string, plan Plan, fechaInicio time.Time) mo.Result[Suscripcion] {
	if strings.TrimSpace(usuarioID) == "" {
		return mo.Err[Suscripcion](ErrFacturaInvalida)
	}
	if plan.precioMensual <= 0 {
		return mo.Err[Suscripcion](ErrPlanInvalido)
	}

	inicio := fechaInicio.UTC()
	vencimiento := inicio.AddDate(0, 0, 30)

	return mo.Ok(Suscripcion{
		id:          uuid.NewString(),
		usuarioID:   usuarioID,
		plan:        plan,
		inicio:      inicio,
		vencimiento: vencimiento,
		activa:      true,
	})
}

func (s Suscripcion) ID() string             { return s.id }
func (s Suscripcion) UsuarioID() string      { return s.usuarioID }
func (s Suscripcion) Plan() Plan             { return s.plan }
func (s Suscripcion) Inicio() time.Time      { return s.inicio }
func (s Suscripcion) Vencimiento() time.Time { return s.vencimiento }
func (s Suscripcion) Activa() bool           { return s.activa }

// EstaVigente verifica si la suscripción está activa y no ha superado su fecha de corte.
func (s Suscripcion) EstaVigente(ahora time.Time) bool {
	return s.activa && ahora.UTC().Before(s.vencimiento)
}

// RenovarPorDias retorna una nueva Suscripcion extendiendo la vigencia desde la fecha actual o vencimiento.
func (s Suscripcion) RenovarPorDias(dias int, referencia time.Time) Suscripcion {
	base := s.vencimiento
	if referencia.UTC().After(base) {
		base = referencia.UTC()
	}
	copia := s
	copia.vencimiento = base.AddDate(0, 0, dias)
	copia.activa = true
	return copia
}

// Factura representa el desglose inmutable de un cobro.
type Factura struct {
	id             string
	suscripcionID  string
	subtotalBase   float64
	descuentoMonto float64
	impuestoMonto  float64
	totalPagar     float64
	emitidaEn      time.Time
}

func (f Factura) ID() string              { return f.id }
func (f Factura) SuscripcionID() string   { return f.suscripcionID }
func (f Factura) SubtotalBase() float64   { return f.subtotalBase }
func (f Factura) DescuentoMonto() float64 { return f.descuentoMonto }
func (f Factura) ImpuestoMonto() float64  { return f.impuestoMonto }
func (f Factura) TotalPagar() float64     { return f.totalPagar }
func (f Factura) EmitidaEn() time.Time    { return f.emitidaEn }

// PoliticaCobro define el contrato polimórfico para calcular el total de una suscripción.
type PoliticaCobro interface {
	CalcularFactura(sub Suscripcion, fechaEmision time.Time) mo.Result[Factura]
}

// CobroEstandarConIVA aplica descuento porcentual y luego IVA sobre el monto con descuento.
type CobroEstandarConIVA struct {
	DescuentoPorcentaje float64
	IVAPorcentaje       float64
}

// CalcularFactura ejecuta la composición secuencial Tarifa Base -> Descuento -> IVA -> Total.
func (c CobroEstandarConIVA) CalcularFactura(sub Suscripcion, fechaEmision time.Time) mo.Result[Factura] {
	if c.DescuentoPorcentaje < 0 || c.DescuentoPorcentaje > 100 {
		return mo.Err[Factura](ErrPorcentajeDescuento)
	}
	if c.IVAPorcentaje < 0 {
		return mo.Err[Factura](ErrIVAInvalido)
	}

	base := sub.plan.precioMensual

	// 1. Calcular descuento sobre tarifa base.
	descuento := redondearDosDecimales(base * (c.DescuentoPorcentaje / 100.0))
	// 2. Aplicar descuento para obtener base imponible.
	baseConDescuento := redondearDosDecimales(base - descuento)
	// 3. Calcular IVA sobre el monto resultante.
	iva := redondearDosDecimales(baseConDescuento * (c.IVAPorcentaje / 100.0))
	// 4. Total final a pagar.
	total := redondearDosDecimales(baseConDescuento + iva)

	return mo.Ok(Factura{
		id:             uuid.NewString(),
		suscripcionID:  sub.id,
		subtotalBase:   base,
		descuentoMonto: descuento,
		impuestoMonto:  iva,
		totalPagar:     total,
		emitidaEn:      fechaEmision.UTC(),
	})
}

func redondearDosDecimales(valor float64) float64 {
	return math.Round(valor*100) / 100
}
