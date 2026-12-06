package reportes

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"inventariotelecom/inventario"
	"inventariotelecom/productos"
	"inventariotelecom/ventas"
)

// Reportable define el comportamiento comun de los reportes.
type Reportable interface {
	GenerarReporte() string
}

// InformeInventario representa un reporte de existencias.
type InformeInventario struct {
	fecha time.Time
}

// InformeVentas representa un reporte de comercializacion.
type InformeVentas struct {
	fecha time.Time
}

// NewReporteInventario crea un reporte de inventario.
func NewReporteInventario() *InformeInventario {
	return &InformeInventario{
		fecha: time.Now(),
	}
}

// NewReporteVentas crea un reporte de ventas.
func NewReporteVentas() *InformeVentas {
	return &InformeVentas{
		fecha: time.Now(),
	}
}

// GenerarReporte implementa la interfaz Reportable
// para mostrar las existencias de todos los productos.
func (r InformeInventario) GenerarReporte() string {
	var resultado strings.Builder

	fmt.Fprintln(&resultado, "==========================================")
	fmt.Fprintln(&resultado, "       REPORTE GENERAL DE INVENTARIO")
	fmt.Fprintln(&resultado, "==========================================")

	fmt.Fprintf(&resultado, "Fecha: %s\n",
		r.fecha.Format("02/01/2006 15:04"))

	existencias := inventario.ListarExistencias()

	if len(existencias) == 0 {
		fmt.Fprintln(&resultado, "No existen movimientos de inventario")
		return resultado.String()
	}

	// Se ordenan los codigos porque los maps de Go
	// no garantizan un orden de recorrido.
	codigos := make([]string, 0, len(existencias))

	for codigo := range existencias {
		codigos = append(codigos, codigo)
	}

	sort.Strings(codigos)

	totalUnidades := 0

	for _, codigo := range codigos {
		cantidad := existencias[codigo]

		nombre := "Producto sin catalogo"

		producto, err := productos.Buscar(codigo)

		if err == nil {
			nombre = producto.Nombre()
		}

		fmt.Fprintf(
			&resultado,
			"Codigo: %s | Producto: %s | Stock: %d\n",
			codigo, nombre, cantidad,
		)

		totalUnidades += cantidad
	}

	fmt.Fprintln(&resultado, "------------------------------------------")

	fmt.Fprintf(&resultado,
		"Total de productos en inventario: %d\n",
		len(existencias))

	fmt.Fprintf(&resultado,
		"Total de unidades disponibles: %d\n",
		totalUnidades)

	return resultado.String()
}

// GenerarReporte implementa la misma interfaz,
// pero presenta informacion de las ventas realizadas.
func (r InformeVentas) GenerarReporte() string {
	var resultado strings.Builder

	fmt.Fprintln(&resultado, "==========================================")
	fmt.Fprintln(&resultado, "         REPORTE GENERAL DE VENTAS")
	fmt.Fprintln(&resultado, "==========================================")

	fmt.Fprintf(&resultado, "Fecha: %s\n",
		r.fecha.Format("02/01/2006 15:04"))

	lista := ventas.ListarVentas()

	if len(lista) == 0 {
		fmt.Fprintln(&resultado, "No existen ventas registradas")
	}

	for _, venta := range lista {
		fmt.Fprintln(&resultado, venta.Detalle())
	}

	fmt.Fprintln(&resultado, "------------------------------------------")

	fmt.Fprintf(&resultado,
		"Total de ventas registradas: %d\n",
		ventas.TotalVentasRegistradas())

	fmt.Fprintf(&resultado,
		"Ingresos totales: $%.2f\n",
		ventas.TotalIngresos())

	return resultado.String()
}

// Verificacion de que ambos structs implementan
// correctamente la interfaz Reportable.
var _ Reportable = (*InformeInventario)(nil)
var _ Reportable = (*InformeVentas)(nil)

// Generar recibe cualquier objeto que implemente Reportable.
// Esto permite aplicar polimorfismo.
func Generar(reporte Reportable) string {
	return reporte.GenerarReporte()
}

// ReporteInventario conserva la compatibilidad
// con el sistema desarrollado anteriormente.
func ReporteInventario() string {
	return Generar(NewReporteInventario())
}

// ReporteVentas genera el informe de comercializacion.
func ReporteVentas() string {
	return Generar(NewReporteVentas())
}

// ReporteStockBajo identifica productos con pocas existencias.
func ReporteStockBajo(minimo int) string {
	if minimo <= 0 {
		return "Error: el stock minimo debe ser mayor a cero"
	}

	var resultado strings.Builder

	fmt.Fprintln(&resultado, "REPORTE DE STOCK BAJO")

	existencias := inventario.ListarExistencias()

	codigos := make([]string, 0, len(existencias))

	for codigo := range existencias {
		codigos = append(codigos, codigo)
	}

	sort.Strings(codigos)

	alertas := 0

	for _, codigo := range codigos {
		cantidad := existencias[codigo]

		if cantidad < minimo {
			fmt.Fprintf(
				&resultado,
				"ALERTA: %s | Stock: %d | Minimo: %d\n",
				codigo, cantidad, minimo,
			)

			alertas++
		}
	}

	if alertas == 0 {
		fmt.Fprintln(&resultado,
			"No se detectaron productos con stock bajo")
	}

	return resultado.String()
}

// ReporteMovimientos muestra las entradas y salidas
// registradas durante la ejecucion del sistema.
func ReporteMovimientos() string {
	var resultado strings.Builder

	fmt.Fprintln(&resultado, "==========================================")
	fmt.Fprintln(&resultado, "        REPORTE DE MOVIMIENTOS")
	fmt.Fprintln(&resultado, "==========================================")

	movimientos := inventario.ConsultarMovimientos()

	if len(movimientos) == 0 {
		fmt.Fprintln(&resultado,
			"No existen movimientos registrados")
	}

	for _, movimiento := range movimientos {
		fmt.Fprintf(
			&resultado,
			"Fecha: %s | Codigo: %s | Tipo: %s | Cantidad: %d\n",
			movimiento.Fecha.Format("02/01/2006 15:04"),
			movimiento.Codigo,
			movimiento.Tipo,
			movimiento.Cantidad,
		)
	}

	fmt.Fprintf(&resultado,
		"Total de movimientos: %d\n",
		len(movimientos))

	return resultado.String()
}

// GenerarTodos utiliza un slice de interfaces para
// ejecutar diferentes tipos de reportes.
func GenerarTodos() string {
	lista := []Reportable{
		NewReporteInventario(),
		NewReporteVentas(),
	}

	var resultado strings.Builder

	for _, reporte := range lista {
		fmt.Fprintln(&resultado, Generar(reporte))
	}

	return resultado.String()
}
