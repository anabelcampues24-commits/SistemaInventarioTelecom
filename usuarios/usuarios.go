package usuarios

import (
	"errors"
	"strings"
)

// Usuario representa una persona registrada en el sistema.
type Usuario struct {
	nombre string
	rol    string
}

// Array que contiene los roles permitidos.
var rolesPermitidos = [3]string{
	"Administrador",
	"Operador",
	"Consultor",
}

// Map que almacena los usuarios mediante su nombre.
var registro = make(map[string]*Usuario)

// validarRol comprueba que el rol exista en el sistema.
func validarRol(rol string) bool {
	for _, r := range rolesPermitidos {
		if r == rol {
			return true
		}
	}

	return false
}

// NewUsuario crea un usuario y valida sus datos.
func NewUsuario(nombre string, rol string) (*Usuario, error) {
	nombre = strings.TrimSpace(nombre)
	rol = strings.TrimSpace(rol)

	if nombre == "" {
		return nil, errors.New("el nombre no puede estar vacio")
	}

	if !validarRol(rol) {
		return nil, errors.New("el rol seleccionado no es valido")
	}

	return &Usuario{
		nombre: nombre,
		rol:    rol,
	}, nil
}

// Nombre devuelve el nombre del usuario.
func (u Usuario) Nombre() string {
	return u.nombre
}

// Rol devuelve el rol asignado.
func (u Usuario) Rol() string {
	return u.rol
}

// SetRol permite modificar el rol del usuario.
// Se utiliza un receptor puntero para actualizar
// directamente el objeto registrado.
func (u *Usuario) SetRol(rol string) error {
	rol = strings.TrimSpace(rol)

	if !validarRol(rol) {
		return errors.New("el rol seleccionado no es valido")
	}

	u.rol = rol

	return nil
}

// Detalle devuelve la informacion del usuario.
func (u Usuario) Detalle() string {
	return "Usuario: " + u.nombre + " - Rol: " + u.rol
}

// TienePermiso verifica los permisos segun el rol.
func (u Usuario) TienePermiso(accion string) bool {
	switch u.rol {
	case "Administrador":
		return accion == "administrar" ||
			accion == "registrar" ||
			accion == "actualizar" ||
			accion == "vender" ||
			accion == "consultar" ||
			accion == "reportes"

	case "Operador":
		return accion == "registrar" ||
			accion == "actualizar" ||
			accion == "vender" ||
			accion == "consultar" ||
			accion == "reportes"

	case "Consultor":
		return accion == "consultar" ||
			accion == "reportes"

	default:
		return false
	}
}

// Registrar almacena un usuario y evita duplicados.
func Registrar(nombre string, rol string) error {
	usuario, err := NewUsuario(nombre, rol)

	if err != nil {
		return err
	}

	if _, existe := registro[usuario.Nombre()]; existe {
		return errors.New("el usuario ya esta registrado")
	}

	registro[usuario.Nombre()] = usuario

	return nil
}

// Buscar localiza un usuario mediante su nombre.
func Buscar(nombre string) (*Usuario, error) {
	nombre = strings.TrimSpace(nombre)

	usuario, existe := registro[nombre]

	if !existe {
		return nil, errors.New("Usuario no encontrado")
	}

	return usuario, nil
}

// RegistrarUsuario mantiene la compatibilidad
// con las funcionalidades del sistema anterior.
func RegistrarUsuario(nombre string, rol string) bool {
	return Registrar(nombre, rol) == nil
}

// ConsultarUsuario muestra los datos registrados.
func ConsultarUsuario(nombre string) string {
	usuario, err := Buscar(nombre)

	if err != nil {
		return err.Error()
	}

	return usuario.Detalle()
}

// ConsultarRol devuelve el rol del usuario.
func ConsultarRol(nombre string) string {
	usuario, err := Buscar(nombre)

	if err != nil {
		return "Rol no encontrado"
	}

	return usuario.Rol()
}

// ActualizarRol modifica el rol registrado.
func ActualizarRol(nombre string, rol string) bool {
	return CambiarRol(nombre, rol) == nil
}

// CambiarRol actualiza el rol con manejo de errores.
func CambiarRol(nombre string, rol string) error {
	usuario, err := Buscar(nombre)

	if err != nil {
		return err
	}

	return usuario.SetRol(rol)
}

// ListarUsuarios devuelve una copia de los usuarios.
func ListarUsuarios() []Usuario {
	lista := make([]Usuario, 0, len(registro))

	for _, usuario := range registro {
		lista = append(lista, *usuario)
	}

	return lista
}

// ListarRoles devuelve los roles permitidos.
func ListarRoles() [3]string {
	return rolesPermitidos
}

// VerificarPermiso comprueba si un usuario
// puede realizar una determinada operacion.
func VerificarPermiso(nombre string, accion string) bool {
	usuario, err := Buscar(nombre)

	if err != nil {
		return false
	}

	return usuario.TienePermiso(accion)
}
