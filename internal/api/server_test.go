package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/destelloamarillo89/sistema-gestion-streaming/internal/api"
	"github.com/destelloamarillo89/sistema-gestion-streaming/internal/catalogo"
	"github.com/destelloamarillo89/sistema-gestion-streaming/internal/suscripciones"
	"github.com/destelloamarillo89/sistema-gestion-streaming/internal/usuarios"
)

func nuevoServidorPrueba() *api.Servidor {
	c1 := catalogo.NuevoContenido("Interestelar", catalogo.TipoPelicula, "Ciencia Ficcion", 2014, 169, 13, []string{"espacio"}, 1).MustGet()
	c2 := catalogo.NuevoContenido("Aventuras en el Bosque", catalogo.TipoSerie, "Animacion", 2024, 24, 0, []string{"infantil"}, 2).MustGet()

	pBasico := suscripciones.NuevoPlan(suscripciones.PlanBasico, 6.99, 1, "HD").MustGet()
	pPremium := suscripciones.NuevoPlan(suscripciones.PlanPremium, 12.99, 4, "4K").MustGet()

	cat := catalogo.NuevoCatalogo([]catalogo.Contenido{c1, c2})
	planes := map[suscripciones.NombrePlan]suscripciones.Plan{
		suscripciones.PlanBasico:  pBasico,
		suscripciones.PlanPremium: pPremium,
	}
	fijo := time.Date(2026, 12, 13, 20, 0, 0, 0, time.UTC)

	return api.NuevoServidor(cat, planes, func() time.Time { return fijo })
}

// 1. Prueba unitaria: valida reglas de dominio, encapsulación y errores explícitos.
func TestUnitarioDominioYFacturacion(t *testing.T) {
	errUser := usuarios.NuevoUsuario("", "correo-malo", "", "RolInvalido")
	if errUser.IsOk() {
		t.Fatalf("se esperaba error al crear usuario con datos inválidos")
	}

	plan := suscripciones.NuevoPlan(suscripciones.PlanPremium, 12.99, 4, "4K").MustGet()
	sub := suscripciones.NuevaSuscripcion("usr-1", plan, time.Now().UTC()).MustGet()
	fac := suscripciones.CobroEstandarConIVA{
		DescuentoPorcentaje: 10,
		IVAPorcentaje:       15,
	}.CalcularFactura(sub, time.Now().UTC()).MustGet()

	// Base 12.99 -> Desc 1.30 -> Neto 11.69 -> IVA 1.75 -> Total 13.44
	if fac.TotalPagar() != 13.44 {
		t.Fatalf("total esperado 13.44, obtenido %.2f", fac.TotalPagar())
	}
}

// 2. Prueba de integración: verifica endpoints HTTP, serialización JSON y flujo entre módulos.
func TestIntegracionHTTPFlujoCompleto(t *testing.T) {
	srv := nuevoServidorPrueba()
	ts := httptest.NewServer(srv.Router())
	defer ts.Close()

	// Health check
	respHealth, err := http.Get(ts.URL + "/health")
	if err != nil {
		t.Fatalf("error en GET /health: %v", err)
	}
	defer respHealth.Body.Close()
	if respHealth.StatusCode != http.StatusOK {
		t.Fatalf("estado esperado 200 en /health, obtenido %d", respHealth.StatusCode)
	}

	// Crear usuario
	bodyUser := []byte(`{"nombre":"Daniel Villanueva","correo":"daniel@uide.edu.ec","clave":"123","rol":"Suscriptor"}`)
	respUser, err := http.Post(ts.URL+"/api/usuarios", "application/json", bytes.NewBuffer(bodyUser))
	if err != nil {
		t.Fatalf("error en POST /api/usuarios: %v", err)
	}
	defer respUser.Body.Close()
	if respUser.StatusCode != http.StatusCreated {
		t.Fatalf("estado esperado 201 al crear usuario, obtenido %d", respUser.StatusCode)
	}

	// Listar catálogo
	respCat, err := http.Get(ts.URL + "/api/catalogo")
	if err != nil {
		t.Fatalf("error en GET /api/catalogo: %v", err)
	}
	defer respCat.Body.Close()

	var items []map[string]any
	if err := json.NewDecoder(respCat.Body).Decode(&items); err != nil {
		t.Fatalf("error decodificando JSON del catálogo: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("se esperaban 2 contenidos en el catálogo, obtenidos %d", len(items))
	}
}

// 3. Prueba de aceptación y concurrencia: control parental, suscripción, reportes y acceso concurrente.
func TestAceptacionYConcurrencia(t *testing.T) {
	srv := nuevoServidorPrueba()
	ts := httptest.NewServer(srv.Router())
	defer ts.Close()

	_, _ = http.Post(ts.URL+"/api/usuarios", "application/json",
		bytes.NewBuffer([]byte(`{"nombre":"Daniel","correo":"daniel@test.com","clave":"abc","rol":"Suscriptor"}`)))
	_, _ = http.Post(ts.URL+"/api/usuarios/perfiles", "application/json",
		bytes.NewBuffer([]byte(`{"nombre":"Infantil","es_infantil":true,"edad_maxima":10,"activar":true}`)))
	_, _ = http.Post(ts.URL+"/api/suscripciones", "application/json",
		bytes.NewBuffer([]byte(`{"plan":"Premium","descuento_porcentaje":0,"iva_porcentaje":15}`)))

	// Obtener IDs del catálogo
	respCat, _ := http.Get(ts.URL + "/api/catalogo")
	var items []struct {
		ID         string `json:"id"`
		EdadMinima int    `json:"edad_minima"`
	}
	_ = json.NewDecoder(respCat.Body).Decode(&items)
	_ = respCat.Body.Close()

	var idAdulto, idInfantil string
	for _, it := range items {
		if it.EdadMinima > 10 {
			idAdulto = it.ID
		} else {
			idInfantil = it.ID
		}
	}

	// Aceptación: perfil infantil (<=10) debe recibir 403 Forbidden al intentar ver contenido 13+
	payloadBloqueado, _ := json.Marshal(map[string]any{"contenido_id": idAdulto, "progreso_pct": 20})
	respBloq, err := http.Post(ts.URL+"/api/reproducciones", "application/json", bytes.NewBuffer(payloadBloqueado))
	if err != nil {
		t.Fatalf("error en petición de reproducción restringida: %v", err)
	}
	_ = respBloq.Body.Close()
	if respBloq.StatusCode != http.StatusForbidden {
		t.Fatalf("se esperaba 403 Forbidden por control parental, obtenido %d", respBloq.StatusCode)
	}

	// Concurrencia: múltiples goroutines consultando catálogo, reproduciendo contenido apto y pidiendo reportes
	var wg sync.WaitGroup
	for i := 0; i < 15; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r1, err1 := http.Get(ts.URL + "/api/catalogo?edad_max=10")
			if err1 == nil {
				_ = r1.Body.Close()
			}

			bodyRep, _ := json.Marshal(map[string]any{"contenido_id": idInfantil, "progreso_pct": 50})
			r2, err2 := http.Post(ts.URL+"/api/reproducciones", "application/json", bytes.NewBuffer(bodyRep))
			if err2 == nil {
				_ = r2.Body.Close()
			}

			r3, err3 := http.Get(ts.URL + "/api/analitica/reportes")
			if err3 == nil {
				_ = r3.Body.Close()
			}
		}()
	}
	wg.Wait()
}
