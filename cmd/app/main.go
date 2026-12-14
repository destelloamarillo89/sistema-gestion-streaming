package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/destelloamarillo89/sistema-gestion-streaming/internal/analitica"
	"github.com/destelloamarillo89/sistema-gestion-streaming/internal/api"
	"github.com/destelloamarillo89/sistema-gestion-streaming/internal/catalogo"
	"github.com/destelloamarillo89/sistema-gestion-streaming/internal/suscripciones"
	"github.com/destelloamarillo89/sistema-gestion-streaming/internal/usuarios"
)

type estadoApp struct {
	usuarioActual *usuarios.Usuario
	perfilActivo  *usuarios.Perfil
	catalogo      catalogo.Catalogo
	suscripcion   *suscripciones.Suscripcion
	analitica     analitica.RegistroAnalitico
	planes        map[suscripciones.NombrePlan]suscripciones.Plan
}

func main() {
	modoWeb := flag.Bool("serve", false, "Inicia el servidor web JSON en :8080")
	puerto := flag.String("addr", ":8080", "Dirección de escucha del servidor web")
	flag.Parse()

	ahora := time.Now().UTC()
	estado := inicializarEstadoBase(ahora)

	if *modoWeb {
		iniciarServidorWeb(*puerto, estado)
		return
	}

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("=== SISTEMA DE GESTIÓN DE STREAMING (GOLANG + FP/POO) ===")

	for {
		mostrarMenuPrincipal(estado)
		opcion := leerTexto(reader, "Elige una opción: ")

		switch opcion {
		case "1":
			estado = flujoUsuarioYPerfiles(reader, estado)
		case "2":
			flujoCatalogoYFiltros(reader, estado)
		case "3":
			estado = flujoSuscripcionYFacturacion(reader, estado, ahora)
		case "4":
			estado = flujoAnaliticaYReportes(reader, estado, ahora)
		case "5":
			iniciarServidorWeb(*puerto, estado)
			return
		case "0":
			fmt.Println("Saliendo del sistema. ¡Hasta luego!")
			return
		default:
			fmt.Println("Opción no válida, intenta de nuevo.")
		}
	}
}

func iniciarServidorWeb(addr string, estado estadoApp) {
	srv := api.NuevoServidor(estado.catalogo, estado.planes, func() time.Time { return time.Now().UTC() })
	fmt.Printf("Servidor web JSON escuchando en http://localhost%s ...\n", addr)
	fmt.Println("Endpoints disponibles: /health, /api/usuarios, /api/usuarios/perfiles, /api/catalogo, /api/catalogo/{id}, /api/suscripciones, /api/suscripciones/renovar, /api/reproducciones, /api/analitica/mi-lista, /api/analitica/reportes")
	if err := http.ListenAndServe(addr, srv.Router()); err != nil {
		fmt.Println("Error al iniciar servidor web:", err)
	}
}

func inicializarEstadoBase(ahora time.Time) estadoApp {
	c1 := catalogo.NuevoContenido("Interestelar", catalogo.TipoPelicula, "Ciencia Ficcion", 2014, 169, 13, []string{"espacio", "tiempo"}, 1).MustGet()
	c2 := catalogo.NuevoContenido("Aventuras en el Bosque", catalogo.TipoSerie, "Animacion", 2024, 24, 0, []string{"infantil", "amigos"}, 2).MustGet()
	c3 := catalogo.NuevoContenido("Oceanos Profundos", catalogo.TipoDocumental, "Naturaleza", 2023, 88, 7, []string{"mar", "fauna"}, 1).MustGet()
	c4 := catalogo.NuevoContenido("El Ultimo Codigo", catalogo.TipoPelicula, "Suspenso", 2025, 122, 16, []string{"hacker", "accion"}, 1).MustGet()

	pBasico := suscripciones.NuevoPlan(suscripciones.PlanBasico, 6.99, 1, "HD").MustGet()
	pEstandar := suscripciones.NuevoPlan(suscripciones.PlanEstandar, 9.99, 2, "Full HD").MustGet()
	pPremium := suscripciones.NuevoPlan(suscripciones.PlanPremium, 12.99, 4, "4K").MustGet()

	_ = ahora
	return estadoApp{
		catalogo:  catalogo.NuevoCatalogo([]catalogo.Contenido{c1, c2, c3, c4}),
		analitica: analitica.NuevoRegistroAnalitico(),
		planes: map[suscripciones.NombrePlan]suscripciones.Plan{
			suscripciones.PlanBasico:   pBasico,
			suscripciones.PlanEstandar: pEstandar,
			suscripciones.PlanPremium:  pPremium,
		},
	}
}

func mostrarMenuPrincipal(estado estadoApp) {
	fmt.Println("\n--- MENÚ PRINCIPAL ---")
	if estado.usuarioActual != nil {
		fmt.Printf("Cuenta: %s (%s) | Activa: %v\n", estado.usuarioActual.Nombre(), estado.usuarioActual.Correo(), estado.usuarioActual.Activo())
	} else {
		fmt.Println("Cuenta: [Sin registrar]")
	}

	if estado.perfilActivo != nil {
		fmt.Printf("Perfil activo: %s (Infantil: %v, Edad máx: %d)\n", estado.perfilActivo.Nombre(), estado.perfilActivo.EsInfantil(), estado.perfilActivo.EdadMaxima())
	} else {
		fmt.Println("Perfil activo: [Ninguno]")
	}

	if estado.suscripcion != nil {
		fmt.Printf("Suscripción: Plan %s | Vence: %s\n", estado.suscripcion.Plan().Nombre(), estado.suscripcion.Vencimiento().Format("2006-01-02"))
	} else {
		fmt.Println("Suscripción: [Sin plan activo]")
	}

	fmt.Println("1. Gestión de Usuarios y Perfiles")
	fmt.Println("2. Catálogo, Búsqueda y Filtros")
	fmt.Println("3. Suscripciones y Facturación")
	fmt.Println("4. Reproducción, Mi Lista, Calificaciones y Reportes")
	fmt.Println("5. Iniciar Servidor Web JSON (:8080)")
	fmt.Println("0. Salir")
}

func flujoUsuarioYPerfiles(reader *bufio.Reader, estado estadoApp) estadoApp {
	fmt.Println("\n[1. USUARIOS Y PERFILES]")
	fmt.Println("a) Registrar nuevo usuario")
	fmt.Println("b) Agregar perfil a usuario actual")
	fmt.Println("c) Seleccionar perfil activo")
	sub := strings.ToLower(leerTexto(reader, "Selecciona (a/b/c): "))

	switch sub {
	case "a":
		nombre := leerTexto(reader, "Nombre completo: ")
		correo := leerTexto(reader, "Correo electrónico: ")
		clave := leerTexto(reader, "Contraseña: ")
		rolStr := leerTexto(reader, "Rol (Suscriptor / Administrador): ")

		rol := usuarios.RolCuenta(strings.TrimSpace(rolStr))
		res := usuarios.NuevoUsuario(nombre, correo, clave, rol)
		if res.IsError() {
			fmt.Println("Error:", res.Error())
			return estado
		}
		u := res.MustGet()
		estado.usuarioActual = &u
		estado.perfilActivo = nil
		fmt.Println("Usuario registrado correctamente con ID:", u.ID())

	case "b":
		if estado.usuarioActual == nil {
			fmt.Println("Primero debes registrar un usuario (opción a).")
			return estado
		}
		nombrePerfil := leerTexto(reader, "Nombre del perfil: ")
		infantilStr := strings.ToLower(leerTexto(reader, "¿Es perfil infantil? (s/n): "))
		esInfantil := infantilStr == "s" || infantilStr == "si" || infantilStr == "sí"
		edadMax := leerEntero(reader, "Edad máxima permitida: ")

		resPerfil := usuarios.NuevoPerfil(nombrePerfil, esInfantil, edadMax)
		if resPerfil.IsError() {
			fmt.Println("Error al crear perfil:", resPerfil.Error())
			return estado
		}

		if estado.suscripcion != nil && len(estado.usuarioActual.Perfiles()) >= estado.suscripcion.Plan().MaxPerfiles() {
			fmt.Printf("Límite de perfiles alcanzado para el plan %s (máx: %d).\n",
				estado.suscripcion.Plan().Nombre(), estado.suscripcion.Plan().MaxPerfiles())
			return estado
		}

		resUser := estado.usuarioActual.ConPerfilAgregado(resPerfil.MustGet())
		if resUser.IsError() {
			fmt.Println("Error al agregar perfil:", resUser.Error())
			return estado
		}

		uActualizado := resUser.MustGet()
		estado.usuarioActual = &uActualizado
		pCreado := resPerfil.MustGet()
		if estado.perfilActivo == nil {
			estado.perfilActivo = &pCreado
		}
		fmt.Println("Perfil agregado exitosamente:", pCreado.Nombre())

	case "c":
		if estado.usuarioActual == nil || len(estado.usuarioActual.Perfiles()) == 0 {
			fmt.Println("No hay perfiles creados todavía.")
			return estado
		}
		perfiles := estado.usuarioActual.Perfiles()
		for i, p := range perfiles {
			fmt.Printf("%d) %s (Infantil: %v, Edad máx: %d)\n", i+1, p.Nombre(), p.EsInfantil(), p.EdadMaxima())
		}
		idx := leerEntero(reader, "Elige el número de perfil: ") - 1
		if idx < 0 || idx >= len(perfiles) {
			fmt.Println("Selección inválida.")
			return estado
		}
		seleccionado := perfiles[idx]
		estado.perfilActivo = &seleccionado
		fmt.Println("Perfil activo cambiado a:", seleccionado.Nombre())

	default:
		fmt.Println("Subopción inválida.")
	}

	return estado
}

func flujoCatalogoYFiltros(reader *bufio.Reader, estado estadoApp) {
	fmt.Println("\n[2. CATÁLOGO Y FILTROS]")
	fmt.Println("a) Ver todo el catálogo")
	fmt.Println("b) Filtrar por género, edad máxima y texto")
	fmt.Println("c) Buscar título por ID")
	sub := strings.ToLower(leerTexto(reader, "Selecciona (a/b/c): "))

	switch sub {
	case "a":
		imprimirContenidos(estado.catalogo.Todos())

	case "b":
		genero := leerTexto(reader, "Género (dejar vacío para omitir): ")
		texto := leerTexto(reader, "Texto en título o etiqueta (dejar vacío para omitir): ")
		edadMax := leerEntero(reader, "Edad máxima (ej. 10, 13, 18 o 99 para sin límite): ")

		criterios := []catalogo.CriterioFiltro{
			catalogo.FiltroEdadMaxima{EdadPermitida: edadMax},
		}
		if strings.TrimSpace(genero) != "" {
			criterios = append(criterios, catalogo.FiltroGenero{Genero: genero})
		}
		if strings.TrimSpace(texto) != "" {
			criterios = append(criterios, catalogo.FiltroTexto{Consulta: texto})
		}

		filtrados := estado.catalogo.FiltrarPorCriterios(criterios)
		imprimirContenidos(filtrados)

	case "c":
		id := leerTexto(reader, "Ingresa el ID del contenido: ")
		op := estado.catalogo.BuscarPorID(id)
		if op.IsAbsent() {
			fmt.Println("No se encontró ningún contenido con ese ID.")
			return
		}
		item := op.MustGet()
		fmt.Printf("- [%s] %s (%s, %d) | Género: %s | Edad mínima: %d+\n",
			item.ID(), item.Titulo(), item.Tipo(), item.Anio(), item.Genero(), item.EdadMinima())

	default:
		fmt.Println("Subopción inválida.")
	}
}

func flujoSuscripcionYFacturacion(reader *bufio.Reader, estado estadoApp, ahora time.Time) estadoApp {
	fmt.Println("\n[3. SUSCRIPCIONES Y FACTURACIÓN]")
	if estado.usuarioActual == nil {
		fmt.Println("Primero registra un usuario en la opción 1.")
		return estado
	}

	fmt.Println("a) Contratar plan (Basico / Estandar / Premium)")
	fmt.Println("b) Renovar suscripción actual (+30 días)")
	sub := strings.ToLower(leerTexto(reader, "Selecciona (a/b): "))

	switch sub {
	case "a":
		planNombre := suscripciones.NombrePlan(strings.TrimSpace(leerTexto(reader, "Nombre del plan (Basico, Estandar, Premium): ")))
		plan, ok := estado.planes[planNombre]
		if !ok {
			fmt.Println("Plan no encontrado.")
			return estado
		}

		resSub := suscripciones.NuevaSuscripcion(estado.usuarioActual.ID(), plan, ahora)
		if resSub.IsError() {
			fmt.Println("Error creando suscripción:", resSub.Error())
			return estado
		}
		nuevaSub := resSub.MustGet()
		estado.suscripcion = &nuevaSub

		desc := leerDecimal(reader, "Descuento % (ej. 0, 10, 15): ")
		iva := leerDecimal(reader, "IVA % (ej. 12, 15): ")

		politica := suscripciones.CobroEstandarConIVA{
			DescuentoPorcentaje: desc,
			IVAPorcentaje:       iva,
		}
		resFac := politica.CalcularFactura(nuevaSub, ahora)
		if resFac.IsError() {
			fmt.Println("Error en facturación:", resFac.Error())
			return estado
		}
		fac := resFac.MustGet()
		fmt.Printf("Factura generada -> Base: $%.2f | Descuento: $%.2f | IVA: $%.2f | Total: $%.2f\n",
			fac.SubtotalBase(), fac.DescuentoMonto(), fac.ImpuestoMonto(), fac.TotalPagar())

	case "b":
		if estado.suscripcion == nil {
			fmt.Println("No tienes una suscripción activa para renovar.")
			return estado
		}
		renovada := estado.suscripcion.RenovarPorDias(30, ahora)
		estado.suscripcion = &renovada
		fmt.Printf("Suscripción renovada. Nueva fecha de vencimiento: %s\n", renovada.Vencimiento().Format("2006-01-02"))

	default:
		fmt.Println("Subopción inválida.")
	}

	return estado
}

func flujoAnaliticaYReportes(reader *bufio.Reader, estado estadoApp, ahora time.Time) estadoApp {
	fmt.Println("\n[4. REPRODUCCIÓN, MI LISTA, CALIFICACIONES Y REPORTES]")
	if estado.perfilActivo == nil {
		fmt.Println("Selecciona o crea un perfil activo primero en la opción 1.")
		return estado
	}

	fmt.Println("a) Registrar reproducción")
	fmt.Println("b) Agregar contenido a 'Mi Lista'")
	fmt.Println("c) Calificar contenido (1 a 5)")
	fmt.Println("d) Generar reportes en JSON")
	sub := strings.ToLower(leerTexto(reader, "Selecciona (a/b/c/d): "))

	todos := estado.catalogo.Todos()
	if len(todos) == 0 {
		fmt.Println("El catálogo está vacío.")
		return estado
	}

	switch sub {
	case "a":
		imprimirContenidos(todos)
		idx := leerEntero(reader, "Elige el número de contenido a reproducir: ") - 1
		if idx < 0 || idx >= len(todos) {
			fmt.Println("Número inválido.")
			return estado
		}
		item := todos[idx]

		if item.EdadMinima() > estado.perfilActivo.EdadMaxima() {
			fmt.Printf("Acceso bloqueado: '%s' requiere edad mínima %d+ y tu perfil permite hasta %d.\n",
				item.Titulo(), item.EdadMinima(), estado.perfilActivo.EdadMaxima())
			return estado
		}

		progreso := leerDecimal(reader, "Porcentaje de avance (0 a 100): ")
		nombrePlan := "SinPlan"
		monto := 0.0
		if estado.suscripcion != nil {
			nombrePlan = string(estado.suscripcion.Plan().Nombre())
			monto = estado.suscripcion.Plan().PrecioMensual()
		}

		resEv := analitica.NuevoEventoReproduccion(
			estado.perfilActivo.ID(),
			item.ID(),
			item.Titulo(),
			item.Genero(),
			nombrePlan,
			monto,
			progreso,
			ahora,
		)
		if resEv.IsError() {
			fmt.Println("Error registrando evento:", resEv.Error())
			return estado
		}
		estado.analitica = estado.analitica.RegistrarEvento(resEv.MustGet())
		fmt.Println("Reproducción registrada para:", item.Titulo())

	case "b":
		imprimirContenidos(todos)
		idx := leerEntero(reader, "Elige el número de contenido para 'Mi Lista': ") - 1
		if idx < 0 || idx >= len(todos) {
			fmt.Println("Número inválido.")
			return estado
		}
		item := todos[idx]
		resLista := estado.analitica.AgregarAMiLista(estado.perfilActivo.ID(), item.ID())
		if resLista.IsError() {
			fmt.Println("Error actualizando Mi Lista:", resLista.Error())
			return estado
		}
		estado.analitica = resLista.MustGet()
		fmt.Printf("Agregado a 'Mi Lista' (%d elementos guardados en este perfil).\n", len(estado.analitica.ObtenerMiLista(estado.perfilActivo.ID())))

	case "c":
		imprimirContenidos(todos)
		idx := leerEntero(reader, "Elige el número de contenido a calificar: ") - 1
		if idx < 0 || idx >= len(todos) {
			fmt.Println("Número inválido.")
			return estado
		}
		item := todos[idx]
		estrellas := leerEntero(reader, "Calificación (1 a 5): ")
		resCal := analitica.NuevaCalificacion(estado.perfilActivo.ID(), item.ID(), estrellas)
		if resCal.IsError() {
			fmt.Println("Error al calificar:", resCal.Error())
			return estado
		}
		estado.analitica = estado.analitica.AgregarCalificacion(resCal.MustGet())
		fmt.Println("Calificación registrada.")

	case "d":
		generadores := []analitica.GeneradorReporte{
			analitica.ReporteTopContenidos{Limite: 5},
			analitica.ReporteGenerosPreferidos{},
			analitica.ReporteIngresosPorPlan{},
		}
		for _, gen := range generadores {
			resRep := estado.analitica.EjecutarReporte(gen, ahora)
			if resRep.IsError() {
				fmt.Println("Reporte no disponible:", resRep.Error())
				continue
			}
			rawJSON, err := json.MarshalIndent(resRep.MustGet(), "", "  ")
			if err != nil {
				fmt.Println("Error al serializar JSON:", err)
				continue
			}
			fmt.Println(string(rawJSON))
		}

	default:
		fmt.Println("Subopción inválida.")
	}

	return estado
}

func imprimirContenidos(lista []catalogo.Contenido) {
	if len(lista) == 0 {
		fmt.Println("No hay contenidos para mostrar.")
		return
	}
	for i, c := range lista {
		fmt.Printf("%d) [%s] %s (%d) | Género: %s | Edad: %d+ | Duración: %d min | ID: %s\n",
			i+1, c.Tipo(), c.Titulo(), c.Anio(), c.Genero(), c.EdadMinima(), c.DuracionMin(), c.ID())
	}
}

func leerTexto(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	texto, _ := reader.ReadString('\n')
	return strings.TrimSpace(texto)
}

func leerEntero(reader *bufio.Reader, prompt string) int {
	for {
		raw := leerTexto(reader, prompt)
		val, err := strconv.Atoi(raw)
		if err == nil {
			return val
		}
		fmt.Println("Ingresa un número entero válido.")
	}
}

func leerDecimal(reader *bufio.Reader, prompt string) float64 {
	for {
		raw := leerTexto(reader, prompt)
		raw = strings.ReplaceAll(raw, ",", ".")
		val, err := strconv.ParseFloat(raw, 64)
		if err == nil {
			return val
		}
		fmt.Println("Ingresa un número válido.")
	}
}
