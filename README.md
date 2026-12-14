# sistema-gestion-streaming

Sistema de gestión para una plataforma de streaming multimedia desarrollado en **Go** combinando **Programación Orientada a Objetos** (encapsulación, constructores, interfaces y polimorfismo), **Programación Funcional** (inmutabilidad por valor, funciones puras, composición y tipos contenedores `Option`/`Result`) y **Servicios Web REST/JSON concurrentes** con pruebas automatizadas.

## Información del Proyecto

* **Institución:** Universidad Internacional del Ecuador (UIDE)
* **Carrera:** Ingeniería en Sistemas de la Información
* **Asignatura:** Programación Orientada a Objetos (Proyecto Final — Unidades 1 a 4)
* **Autor / Grupo:** Daniel Villanueva
* **Fecha:** 13 de diciembre de 2026
* **Objetivo del programa:** Administrar de forma integral una plataforma de streaming multimedia con doble enfoque (experiencia de usuario/suscriptor con control parental y analítica de gestión para administrador), exponiendo servicios web concurrentes en JSON y validando su integridad mediante pruebas unitarias, de integración y de aceptación.

## Arquitectura del proyecto

* `cmd/app/main.go`: punto de entrada con menú interactivo por consola (`bufio`) y modo servidor web HTTP (`--serve`), orquestación de módulos y exportación de reportes en JSON.
* `internal/api/server.go`: capa de servicios web REST en JSON (10 endpoints) protegida frente a condiciones de carrera mediante `sync.RWMutex`.
* `internal/api/server_test.go`: suite de pruebas unitarias, de integración HTTP, de aceptación (control parental) y concurrencia con `sync.WaitGroup`.
* `pkg/fp`: utilidades funcionales genéricas y puras (`FilterPure`, `MapPure`, `ReducePure`, `FindOption`, `Pipe`).
* `internal/usuarios`: gestión de cuentas (`Administrador`, `Suscriptor`), baja lógica, subperfiles (estándar e infantil con control parental) e interfaz `AutenticadorUsuario`.
* `internal/catalogo`: gestión de películas, series y documentales, búsquedas con `mo.Option` y filtrado multicriterio polimórfico mediante `CriterioFiltro`.
* `internal/suscripciones`: planes (`Basico`, `Estandar`, `Premium`), vigencias con `time.Time`, cálculo secuencial de facturación (`Tarifa Base -> Descuento -> IVA -> Total`) e interfaz `PoliticaCobro`.
* `internal/analitica`: historial de reproducción, "Mi Lista", calificaciones y reportes estadísticos polimórficos (`GeneradorReporte`) agrupados y reducidos con `samber/lo`.
* `docs/`: documentación de planeación, avance e informe final del proyecto.

## Servicios Web Expuestos (JSON)

* `GET /health`: estado operativo del servidor y marca de tiempo.
* `POST /api/usuarios`: registro de cuentas principales (`Suscriptor` o `Administrador`).
* `POST /api/usuarios/perfiles`: creación y asociación de perfiles estándar o infantiles con control parental.
* `GET /api/catalogo`: consulta del catálogo completo o filtrado por query params (`genero`, `texto`, `edad_max`).
* `GET /api/catalogo/{id}`: búsqueda de contenido por ID mediante `mo.Option`.
* `POST /api/suscripciones`: contratación de plan (`Basico`, `Estandar`, `Premium`) y cálculo de factura con descuento e IVA.
* `POST /api/suscripciones/renovar`: extensión de vigencia de la suscripción activa.
* `POST /api/reproducciones`: registro de avance de reproducción con validación de control parental (`403 Forbidden` si supera la edad permitida).
* `POST /api/analitica/mi-lista`: incorporación de títulos a la lista personalizada del perfil activo.
* `GET /api/analitica/reportes`: generación en JSON de los reportes estadísticos (`TopContenidos`, `GenerosPreferidos`, `IngresosPorPlan`).

## Librerías utilizadas

* `github.com/samber/lo`: operaciones funcionales sobre colecciones sin mutar los slices originales.
* `github.com/samber/mo`: manejo explícito de ausencia (`Option`) y resultados/errores (`Result`).
* `github.com/google/uuid`: generación de identificadores únicos para entidades y facturas.
* Biblioteca estándar de Go (`net/http`, `encoding/json`, `sync`, `testing`, `net/http/httptest`): servicios web, serialización JSON, concurrencia segura y pruebas.

## Ejecución y Pruebas

Desde la raíz del repositorio en la terminal:

```bash
go mod tidy
```

* **Iniciar servidor web JSON (`http://localhost:8080`):**
```bash
go run ./cmd/app --serve
```

* **Iniciar menú interactivo por consola (CLI):**
```bash
go run ./cmd/app
```

* **Ejecutar pruebas unitarias, de integración, aceptación y concurrencia (`-race`):**
```powershell
$env:CGO_ENABLED="1"
go test -v -race ./...
```
