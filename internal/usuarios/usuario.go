package usuarios

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/samber/mo"
)

// Errores explícitos de dominio para gestión de cuentas y perfiles.
var (
	ErrNombreVacio       = errors.New("el nombre no puede estar vacío")
	ErrCorreoInvalido    = errors.New("el correo electrónico no es válido")
	ErrRolInvalido       = errors.New("rol de usuario no válido (use 'Administrador' o 'Suscriptor')")
	ErrEdadInvalida      = errors.New("la edad máxima del perfil debe ser mayor a 0")
	ErrPerfilDuplicado   = errors.New("ya existe un perfil con ese nombre en la cuenta")
	ErrLimitePerfiles    = errors.New("se alcanzó el límite máximo de perfiles permitidos para la cuenta")
	ErrUsuarioInactivo   = errors.New("la cuenta de usuario se encuentra inactiva")
	ErrCredencialesMalas = errors.New("credenciales inválidas para iniciar sesión")
)

const MaxPerfilesPorCuenta = 5

// RolCuenta representa los roles permitidos en el sistema.
type RolCuenta string

const (
	RolSuscriptor    RolCuenta = "Suscriptor"
	RolAdministrador RolCuenta = "Administrador"
)

// Perfil representa un subperfil asociado a una cuenta de usuario (estándar o infantil)[cite: 9].
type Perfil struct {
	id         string
	nombre     string
	esInfantil bool
	edadMaxima int
}

// NuevoPerfil construye un Perfil validando sus reglas de negocio de forma pura.
func NuevoPerfil(nombre string, esInfantil bool, edadMaxima int) mo.Result[Perfil] {
	nombreLimpio := strings.TrimSpace(nombre)
	if nombreLimpio == "" {
		return mo.Err[Perfil](ErrNombreVacio)
	}
	if edadMaxima <= 0 {
		return mo.Err[Perfil](ErrEdadInvalida)
	}
	// Si es infantil, forzamos un tope de edad seguro si se pasa un valor mayor a 12.
	edadEfectiva := edadMaxima
	if esInfantil && edadMaxima > 12 {
		edadEfectiva = 12
	}

	return mo.Ok(Perfil{
		id:         uuid.NewString(),
		nombre:     nombreLimpio,
		esInfantil: esInfantil,
		edadMaxima: edadEfectiva,
	})
}

func (p Perfil) ID() string       { return p.id }
func (p Perfil) Nombre() string   { return p.nombre }
func (p Perfil) EsInfantil() bool { return p.esInfantil }
func (p Perfil) EdadMaxima() int  { return p.edadMaxima }

// Usuario encapsula la cuenta principal y su colección de perfiles[cite: 9].
type Usuario struct {
	id       string
	nombre   string
	correo   string
	clave    string
	rol      RolCuenta
	activo   bool
	perfiles []Perfil
}

// NuevoUsuario crea una cuenta activa validando campos obligatorios.
func NuevoUsuario(nombre, correo, clave string, rol RolCuenta) mo.Result[Usuario] {
	nombreLimpio := strings.TrimSpace(nombre)
	correoLimpio := strings.TrimSpace(strings.ToLower(correo))

	if nombreLimpio == "" {
		return mo.Err[Usuario](ErrNombreVacio)
	}
	if correoLimpio == "" || !strings.Contains(correoLimpio, "@") {
		return mo.Err[Usuario](ErrCorreoInvalido)
	}
	if rol != RolSuscriptor && rol != RolAdministrador {
		return mo.Err[Usuario](ErrRolInvalido)
	}
	if strings.TrimSpace(clave) == "" {
		return mo.Err[Usuario](ErrCredencialesMalas)
	}

	return mo.Ok(Usuario{
		id:       uuid.NewString(),
		nombre:   nombreLimpio,
		correo:   correoLimpio,
		clave:    clave,
		rol:      rol,
		activo:   true,
		perfiles: []Perfil{},
	})
}

func (u Usuario) ID() string         { return u.id }
func (u Usuario) Nombre() string     { return u.nombre }
func (u Usuario) Correo() string     { return u.correo }
func (u Usuario) Rol() RolCuenta     { return u.rol }
func (u Usuario) Activo() bool       { return u.activo }
func (u Usuario) Perfiles() []Perfil { return append([]Perfil(nil), u.perfiles...) }

// ConPerfilAgregado devuelve una nueva instancia de Usuario con el perfil añadido,
// sin mutar el Usuario original ni su slice de perfiles[cite: 9, 10].
func (u Usuario) ConPerfilAgregado(nuevo Perfil) mo.Result[Usuario] {
	if !u.activo {
		return mo.Err[Usuario](ErrUsuarioInactivo)
	}
	if len(u.perfiles) >= MaxPerfilesPorCuenta {
		return mo.Err[Usuario](ErrLimitePerfiles)
	}

	// Verificamos duplicados por nombre (insensible a mayúsculas) usando samber/lo.
	existe := lo.SomeBy(u.perfiles, func(p Perfil) bool {
		return strings.EqualFold(p.nombre, nuevo.nombre)
	})
	if existe {
		return mo.Err[Usuario](ErrPerfilDuplicado)
	}

	perfilesActualizados := make([]Perfil, 0, len(u.perfiles)+1)
	perfilesActualizados = append(perfilesActualizados, u.perfiles...)
	perfilesActualizados = append(perfilesActualizados, nuevo)

	copia := u
	copia.perfiles = perfilesActualizados
	return mo.Ok(copia)
}

// Desactivar retorna una copia de Usuario con baja lógica (activo = false)[cite: 9].
func (u Usuario) Desactivar() Usuario {
	copia := u
	copia.activo = false
	return copia
}

// AutenticadorUsuario define el contrato polimórfico para validar acceso de cuentas[cite: 10].
type AutenticadorUsuario interface {
	Autenticar(correo, clave string) mo.Result[Usuario]
}

// ValidadorCredencialesSimple implementa AutenticadorUsuario sobre una colección en memoria.
type ValidadorCredencialesSimple struct {
	cuentas []Usuario
}

func NuevoValidadorCredenciales(cuentas []Usuario) ValidadorCredencialesSimple {
	return ValidadorCredencialesSimple{
		cuentas: append([]Usuario(nil), cuentas...),
	}
}

// Autenticar busca una cuenta activa por correo y valida la clave sin mutar el estado.
func (v ValidadorCredencialesSimple) Autenticar(correo, clave string) mo.Result[Usuario] {
	correoBuscado := strings.TrimSpace(strings.ToLower(correo))

	encontrado, ok := lo.Find(v.cuentas, func(u Usuario) bool {
		return u.correo == correoBuscado
	})
	if !ok {
		return mo.Err[Usuario](ErrCredencialesMalas)
	}
	if !encontrado.activo {
		return mo.Err[Usuario](ErrUsuarioInactivo)
	}
	if encontrado.clave != clave {
		return mo.Err[Usuario](ErrCredencialesMalas)
	}

	return mo.Ok(encontrado)
}
