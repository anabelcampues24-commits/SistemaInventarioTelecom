package productos

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// Producto representa un equipo o material de telecomunicaciones.
type Producto struct {
	codigo string
	nombre string
	precio float64
}

// Categorias disponibles para los equipos de telecomunicaciones.
var categorias = [5]string{
	"Equipos de red",
	"Fibra optica",
	"Antenas",
	"Accesorios",
	"Herramientas",
}

// Map que almacena los productos mediante su codigo unico.
var catalogo = make(map[string]*Producto)

// NewProducto crea un producto y valida sus datos.
func NewProducto(codigo string, nombre string, precio float64) (*Producto, error) {
	codigo = strings.TrimSpace(codigo)
	nombre = strings.TrimSpace(nombre)

	if codigo == "" {
		return nil, errors.New("el codigo no puede estar vacio")
	}

	if nombre == "" {
		return nil, errors.New("el nombre no puede estar vacio")
	}

	if precio <= 0 || math.IsNaN(precio) || math.IsInf(precio, 0) {
		return nil, errors.New("el precio debe ser valido y mayor a cero")
	}

	return &Producto{
		codigo: codigo,
		nombre: nombre,
		precio: precio,
	}, nil
}

// Codigo devuelve el codigo del producto.
func (p Producto) Codigo() string {
	return p.codigo
}

// Nombre devuelve el nombre del producto.
func (p Producto) Nombre() string {
	return p.nombre
}

// Precio devuelve el precio actual del producto.
func (p Producto) Precio() float64 {
	return p.precio
}

// SetPrecio modifica el precio mediante una validacion.
func (p *Producto) SetPrecio(precio float64) error {
	if precio <= 0 || math.IsNaN(precio) || math.IsInf(precio, 0) {
		return errors.New("el precio debe ser valido y mayor a cero")
	}

	p.precio = precio
	return nil
}

// SetNombre permite actualizar el nombre del producto.
func (p *Producto) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)

	if nombre == "" {
		return errors.New("el nombre no puede estar vacio")
	}

	p.nombre = nombre
	return nil
}

// Detalle devuelve la informacion del producto.
func (p Producto) Detalle() string {
	return fmt.Sprintf("%s - $%.2f", p.nombre, p.precio)
}

// Registrar registra un producto y evita codigos duplicados.
func Registrar(codigo string, nombre string, precio float64) error {
	producto, err := NewProducto(codigo, nombre, precio)

	if err != nil {
		return err
	}

	if _, existe := catalogo[producto.Codigo()]; existe {
		return errors.New("el codigo del producto ya existe")
	}

	catalogo[producto.Codigo()] = producto
	return nil
}

// Buscar localiza un producto mediante su codigo.
func Buscar(codigo string) (*Producto, error) {
	producto, existe := catalogo[codigo]

	if !existe {
		return nil, errors.New("producto no encontrado")
	}

	return producto, nil
}

// RegistrarProducto conserva la compatibilidad con el sistema anterior.
func RegistrarProducto(codigo string, nombre string, precio float64) bool {
	return Registrar(codigo, nombre, precio) == nil
}

// ConsultarProducto muestra la informacion de un producto.
func ConsultarProducto(codigo string) string {
	producto, err := Buscar(codigo)

	if err != nil {
		return err.Error()
	}

	return producto.Detalle()
}

// ActualizarProducto modifica el precio de un producto registrado.
func ActualizarProducto(codigo string, precio float64) bool {
	producto, err := Buscar(codigo)

	if err != nil {
		return false
	}

	return producto.SetPrecio(precio) == nil
}

// EliminarProducto elimina un producto del catalogo.
func EliminarProducto(codigo string) bool {
	if _, existe := catalogo[codigo]; !existe {
		return false
	}

	delete(catalogo, codigo)
	return true
}

// ListarProductos devuelve un slice de productos registrados.
func ListarProductos() []Producto {
	lista := make([]Producto, 0, len(catalogo))

	for _, producto := range catalogo {
		lista = append(lista, *producto)
	}

	return lista
}

// ListarCategorias devuelve las categorias disponibles.
func ListarCategorias() [5]string {
	return categorias
}
