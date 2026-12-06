package ventas

import (
	"errors"
	"fmt"
	"math"
	"time"

	"inventariotelecom/inventario"
	"inventariotelecom/productos"
)

// Venta representa la comercializacion de un producto.
type Venta struct {
	id       int
	codigo   string
	nombre   string
	cantidad int
	precio   float64
	fecha    time.Time
}

// Slice que almacena el historial de ventas.
var ventasRegistradas []*Venta

// NewVenta crea una venta y valida sus datos.
func NewVenta(id int, codigo string, cantidad int) (*Venta, error) {
	if id <= 0 {
		return nil, errors.New("identificador de venta incorrecto")
	}

	if cantidad <= 0 {
		return nil, errors.New("la cantidad debe ser mayor a cero")
	}

	// Se consulta el producto en el catalogo.
	producto, err := productos.Buscar(codigo)

	if err != nil {
		return nil, err
	}

	return &Venta{
		id:       id,
		codigo:   producto.Codigo(),
		nombre:   producto.Nombre(),
		cantidad: cantidad,
		precio:   producto.Precio(),
		fecha:    time.Now(),
	}, nil
}

// ID devuelve el identificador de la venta.
func (v Venta) ID() int {
	return v.id
}

// Codigo devuelve el codigo del producto.
func (v Venta) Codigo() string {
	return v.codigo
}

// Nombre devuelve el nombre del producto.
func (v Venta) Nombre() string {
	return v.nombre
}

// Cantidad devuelve las unidades comercializadas.
func (v Venta) Cantidad() int {
	return v.cantidad
}

// Precio devuelve el precio unitario.
func (v Venta) Precio() float64 {
	return v.precio
}

// Fecha devuelve la fecha de la venta.
func (v Venta) Fecha() time.Time {
	return v.fecha
}

// Total calcula el valor total de la venta.
func (v Venta) Total() float64 {
	return v.precio * float64(v.cantidad)
}

// Detalle devuelve la informacion completa de la venta.
func (v Venta) Detalle() string {
	return fmt.Sprintf(
		"Venta: %d | Producto: %s | Codigo: %s | Cantidad: %d | Precio: $%.2f | Total: $%.2f | Fecha: %s",
		v.id,
		v.nombre,
		v.codigo,
		v.cantidad,
		v.precio,
		v.Total(),
		v.fecha.Format("02/01/2006 15:04"),
	)
}

// Registrar registra una venta con manejo de errores.
func Registrar(codigo string, cantidad int) error {
	id := len(ventasRegistradas) + 1

	venta, err := NewVenta(id, codigo, cantidad)

	if err != nil {
		return err
	}

	if math.IsInf(venta.Total(), 0) {
		return errors.New("el valor total de la venta es demasiado grande")
	}

	// El inventario valida las existencias antes de
	// descontar las unidades. Si ocurre un error,
	// la venta no se almacena.
	err = inventario.RetirarMercaderia(
		venta.Codigo(),
		venta.Cantidad(),
	)

	if err != nil {
		return fmt.Errorf("no se pudo registrar la venta: %w", err)
	}

	// La venta se guarda solamente cuando el descuento
	// de las existencias se realiza correctamente.
	ventasRegistradas = append(ventasRegistradas, venta)

	return nil
}

// RegistrarVenta mantiene la compatibilidad
// con las funciones del sistema anterior.
func RegistrarVenta(codigo string, cantidad int) bool {
	return Registrar(codigo, cantidad) == nil
}

// CalcularTotal calcula el valor de una venta.
func CalcularTotal(precio float64, cantidad int) float64 {
	if precio <= 0 || cantidad <= 0 ||
		math.IsNaN(precio) || math.IsInf(precio, 0) {
		return 0
	}

	total := precio * float64(cantidad)

	if math.IsInf(total, 0) {
		return 0
	}

	return total
}

// ConsultarVenta consulta una venta por su identificador.
func ConsultarVenta(idVenta int) string {
	if idVenta < 1 || idVenta > len(ventasRegistradas) {
		return "Venta no encontrada"
	}

	return ventasRegistradas[idVenta-1].Detalle()
}

// ValidarVenta comprueba el producto y el stock disponible.
func ValidarVenta(codigo string, cantidad int) bool {
	producto, err := productos.Buscar(codigo)

	if err != nil {
		return false
	}

	return inventario.VerificarStock(
		producto.Codigo(),
		cantidad,
	)
}

// TotalVentasRegistradas devuelve el numero de ventas.
func TotalVentasRegistradas() int {
	return len(ventasRegistradas)
}

// ListarVentas devuelve una copia del historial de ventas.
func ListarVentas() []Venta {
	lista := make([]Venta, 0, len(ventasRegistradas))

	for _, venta := range ventasRegistradas {
		lista = append(lista, *venta)
	}

	return lista
}

// TotalIngresos calcula los ingresos de todas las ventas.
func TotalIngresos() float64 {
	total := 0.0

	for _, venta := range ventasRegistradas {
		total += venta.Total()
	}

	return total
}
