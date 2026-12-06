package inventario

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Movimiento representa una entrada o salida de mercaderia.
type Movimiento struct {
	Codigo   string
	Tipo     string
	Cantidad int
	Fecha    time.Time
}

// Inventario administra las existencias y los movimientos.
type Inventario struct {
	existencias map[string]int
	movimientos []Movimiento
}

// NewInventario crea una nueva instancia del inventario.
func NewInventario() *Inventario {
	return &Inventario{
		existencias: make(map[string]int),
		movimientos: make([]Movimiento, 0),
	}
}

// Instancia principal del inventario.
var bodega = NewInventario()

// Entrada registra el ingreso de productos a bodega.
func (i *Inventario) Entrada(codigo string, cantidad int) error {
	codigo = strings.TrimSpace(codigo)

	if codigo == "" {
		return errors.New("el codigo no puede estar vacio")
	}

	if cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor a cero")
	}

	// Si el producto existe, se incrementan sus existencias.
	// Si no existe, el map crea un nuevo registro.
	i.existencias[codigo] += cantidad

	i.registrarMovimiento(codigo, "Entrada", cantidad)

	return nil
}

// Salida registra el retiro de productos de bodega.
func (i *Inventario) Salida(codigo string, cantidad int) error {
	codigo = strings.TrimSpace(codigo)

	if cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor a cero")
	}

	stock, existe := i.existencias[codigo]

	if !existe {
		return errors.New("producto no registrado en inventario")
	}

	// Se valida el stock antes de descontar las unidades.
	// Esto evita que el inventario tenga cantidades negativas.
	if stock < cantidad {
		return fmt.Errorf(
			"stock insuficiente: disponible %d, solicitado %d",
			stock, cantidad,
		)
	}

	i.existencias[codigo] -= cantidad

	i.registrarMovimiento(codigo, "Salida", cantidad)

	return nil
}

// Stock devuelve las existencias actuales de un producto.
func (i *Inventario) Stock(codigo string) int {
	return i.existencias[strings.TrimSpace(codigo)]
}

// Disponible verifica si existe suficiente mercaderia.
func (i *Inventario) Disponible(codigo string, cantidad int) bool {
	return cantidad > 0 && i.Stock(codigo) >= cantidad
}

// registrarMovimiento almacena el historial de operaciones.
func (i *Inventario) registrarMovimiento(
	codigo string, tipo string, cantidad int,
) {
	movimiento := Movimiento{
		Codigo:   codigo,
		Tipo:     tipo,
		Cantidad: cantidad,
		Fecha:    time.Now(),
	}

	i.movimientos = append(i.movimientos, movimiento)
}

// Historial devuelve una copia de los movimientos registrados.
func (i *Inventario) Historial() []Movimiento {
	historial := make([]Movimiento, len(i.movimientos))
	copy(historial, i.movimientos)

	return historial
}

// Existencias devuelve una copia del inventario actual.
func (i *Inventario) Existencias() map[string]int {
	resultado := make(map[string]int)

	for codigo, cantidad := range i.existencias {
		resultado[codigo] = cantidad
	}

	return resultado
}

// RegistrarEntrada mantiene la compatibilidad con el sistema anterior.
func RegistrarEntrada(codigo string, cantidad int) bool {
	return bodega.Entrada(codigo, cantidad) == nil
}

// RegistrarSalida mantiene la compatibilidad con el sistema anterior.
func RegistrarSalida(codigo string, cantidad int) bool {
	return bodega.Salida(codigo, cantidad) == nil
}

// ConsultarStock muestra las existencias disponibles.
func ConsultarStock(codigo string) int {
	return bodega.Stock(codigo)
}

// VerificarStock comprueba la disponibilidad.
func VerificarStock(codigo string, cantidad int) bool {
	return bodega.Disponible(codigo, cantidad)
}

// IngresarMercaderia registra entradas con manejo de errores.
func IngresarMercaderia(codigo string, cantidad int) error {
	return bodega.Entrada(codigo, cantidad)
}

// RetirarMercaderia registra salidas con manejo de errores.
func RetirarMercaderia(codigo string, cantidad int) error {
	return bodega.Salida(codigo, cantidad)
}

// ConsultarMovimientos devuelve el historial de bodega.
func ConsultarMovimientos() []Movimiento {
	return bodega.Historial()
}

// ListarExistencias devuelve todos los productos y sus cantidades.
func ListarExistencias() map[string]int {
	return bodega.Existencias()
}
