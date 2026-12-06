package proveedores

import (
	"errors"
	"strings"
)

// Proveedor representa una empresa comercializadora
// de equipos y materiales de telecomunicaciones.
type Proveedor struct {
	ruc      string
	nombre   string
	telefono string
}

// Slice que almacena los proveedores registrados.
var registro []*Proveedor

// NewProveedor crea un proveedor y valida sus datos.
func NewProveedor(ruc string, nombre string, telefono string) (*Proveedor, error) {
	ruc = strings.TrimSpace(ruc)
	nombre = strings.TrimSpace(nombre)
	telefono = strings.TrimSpace(telefono)

	if ruc == "" {
		return nil, errors.New("el RUC no puede estar vacio")
	}

	if nombre == "" {
		return nil, errors.New("el nombre no puede estar vacio")
	}

	if telefono == "" {
		return nil, errors.New("el telefono no puede estar vacio")
	}

	return &Proveedor{
		ruc:      ruc,
		nombre:   nombre,
		telefono: telefono,
	}, nil
}

// RUC devuelve la identificacion del proveedor.
func (p Proveedor) RUC() string {
	return p.ruc
}

// Nombre devuelve el nombre del proveedor.
func (p Proveedor) Nombre() string {
	return p.nombre
}

// Telefono devuelve el numero de contacto.
func (p Proveedor) Telefono() string {
	return p.telefono
}

// SetNombre permite actualizar el nombre del proveedor.
func (p *Proveedor) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)

	if nombre == "" {
		return errors.New("el nombre no puede estar vacio")
	}

	p.nombre = nombre
	return nil
}

// SetTelefono actualiza el contacto del proveedor.
func (p *Proveedor) SetTelefono(telefono string) error {
	telefono = strings.TrimSpace(telefono)

	if telefono == "" {
		return errors.New("el telefono no puede estar vacio")
	}

	p.telefono = telefono
	return nil
}

// Detalle devuelve la informacion del proveedor.
func (p Proveedor) Detalle() string {
	return p.nombre + " - " + p.telefono
}

// Registrar agrega un proveedor al slice.
// Antes de registrarlo, comprueba que el RUC no este duplicado.
func Registrar(ruc string, nombre string, telefono string) error {
	proveedor, err := NewProveedor(ruc, nombre, telefono)

	if err != nil {
		return err
	}

	for _, p := range registro {
		if p.RUC() == proveedor.RUC() {
			return errors.New("el proveedor ya esta registrado")
		}
	}

	registro = append(registro, proveedor)

	return nil
}

// Buscar localiza un proveedor mediante su RUC.
func Buscar(ruc string) (*Proveedor, error) {
	ruc = strings.TrimSpace(ruc)

	for _, p := range registro {
		if p.RUC() == ruc {
			return p, nil
		}
	}

	return nil, errors.New("Proveedor no encontrado")
}

// RegistrarProveedor mantiene la compatibilidad
// con las funcionalidades del sistema anterior.
func RegistrarProveedor(ruc string, nombre string, telefono string) bool {
	return Registrar(ruc, nombre, telefono) == nil
}

// ConsultarProveedor muestra los datos registrados.
func ConsultarProveedor(ruc string) string {
	proveedor, err := Buscar(ruc)

	if err != nil {
		return err.Error()
	}

	return proveedor.Detalle()
}

// ActualizarProveedor modifica el telefono registrado.
func ActualizarProveedor(ruc string, telefono string) bool {
	proveedor, err := Buscar(ruc)

	if err != nil {
		return false
	}

	return proveedor.SetTelefono(telefono) == nil
}

// EliminarProveedor elimina un proveedor del slice.
func EliminarProveedor(ruc string) bool {
	ruc = strings.TrimSpace(ruc)

	for i, p := range registro {
		if p.RUC() == ruc {
			// Se elimina el elemento sin alterar
			// el orden de los proveedores restantes.
			registro = append(registro[:i], registro[i+1:]...)
			return true
		}
	}

	return false
}

// ListarProveedores devuelve una copia de los proveedores.
func ListarProveedores() []Proveedor {
	lista := make([]Proveedor, 0, len(registro))

	for _, p := range registro {
		lista = append(lista, *p)
	}

	return lista
}
