package api

import (
	"net/http"
	"strconv"
	"time"

	"inventariotelecom/reportes"
)

// ReporteJSON representa la informacion
// generada por los diferentes reportes.
type ReporteJSON struct {
	Tipo      string    `json:"tipo"`
	Fecha     time.Time `json:"fecha"`
	Contenido string    `json:"contenido"`
}

// Servicio 17: generar reporte de inventario.
func reporteInventario(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, ReporteJSON{
		Tipo:      "Reporte general de inventario",
		Fecha:     time.Now(),
		Contenido: reportes.ReporteInventario(),
	})
}

// Servicio 18: generar reporte de ventas.
func reporteVentas(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, ReporteJSON{
		Tipo:      "Reporte general de ventas",
		Fecha:     time.Now(),
		Contenido: reportes.ReporteVentas(),
	})
}

// Servicio 19: generar reporte de stock bajo.
func reporteStockBajo(w http.ResponseWriter, r *http.Request) {
	minimo := 10

	valor := r.URL.Query().Get("minimo")

	if valor != "" {
		numero, err := strconv.Atoi(valor)

		if err != nil || numero <= 0 {
			responderJSON(w, http.StatusBadRequest, map[string]string{
				"error": "El stock minimo debe ser un numero entero mayor a cero",
			})
			return
		}

		minimo = numero
	}

	responderJSON(w, http.StatusOK, map[string]interface{}{
		"tipo":      "Reporte de stock bajo",
		"fecha":     time.Now(),
		"minimo":    minimo,
		"contenido": reportes.ReporteStockBajo(minimo),
	})
}

// Servicio 20: generar reporte de movimientos.
func reporteMovimientos(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, ReporteJSON{
		Tipo:      "Reporte de movimientos",
		Fecha:     time.Now(),
		Contenido: reportes.ReporteMovimientos(),
	})
}
