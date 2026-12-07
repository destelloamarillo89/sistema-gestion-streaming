# sistema-gestion-streaming

Sistema de gestión para una plataforma de streaming multimedia desarrollado en **Go** combinando **Programación Orientada a Objetos** (encapsulación, constructores, interfaces y polimorfismo) y **Programación Funcional** (inmutabilidad por valor, funciones puras, composición y tipos contenedores `Option`/`Result`).

## Arquitectura del proyecto

* `cmd/app/main.go`: punto de entrada con menú interactivo por consola (`bufio`), orquestación de módulos y exportación de reportes en JSON.
* `pkg/fp`: utilidades funcionales genéricas y puras (`FilterPure`, `MapPure`, `ReducePure`, `FindOption`, `Pipe`).
* `internal/usuarios`: gestión de cuentas (`Administrador`, `Suscriptor`), baja lógica, subperfiles (estándar e infantil con control parental) e interfaz `AutenticadorUsuario`.
* `internal/catalogo`: gestión de películas, series y documentales, búsquedas con `mo.Option` y filtrado multicriterio polimórfico mediante `CriterioFiltro`.
* `internal/suscripciones`: planes (`Basico`, `Estandar`, `Premium`), vigencias con `time.Time`, cálculo secuencial de facturación (`Tarifa Base -> Descuento -> IVA -> Total`) e interfaz `PoliticaCobro`.
* `internal/analitica`: historial de reproducción, "Mi Lista", calificaciones y reportes estadísticos polimórficos (`GeneradorReporte`) agrupados y reducidos con `samber/lo`.
* `docs/`: documentación de planeación y avance del proyecto.

## Librerías utilizadas

* `github.com/samber/lo`: operaciones funcionales sobre colecciones sin mutar los slices originales.
* `github.com/samber/mo`: manejo explícito de ausencia (`Option`) y resultados/errores (`Result`).
* `github.com/google/uuid`: generación de identificadores únicos para entidades y facturas.

## Ejecución

Desde la raíz del repositorio en la terminal:

```bash
go mod tidy
go run ./cmd/app
