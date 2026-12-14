package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"inventariotelecom/inventario"
	"inventariotelecom/productos"
	"inventariotelecom/ventas"
)

// VentaJSON representa la informacion de una venta
// para su serializacion en formato JSON.
type VentaJSON struct {
	ID       int       `json:"id"`
	Codigo   string    `json:"codigo"`
	Nombre   string    `json:"nombre"`
	Cantidad int       `json:"cantidad"`
	Precio   float64   `json:"precio"`
	Total    float64   `json:"total"`
	Fecha    time.Time `json:"fecha"`
}

// convertirVenta permite conservar la encapsulacion.
func convertirVenta(v ventas.Venta) VentaJSON {
	return VentaJSON{
		ID:       v.ID(),
		Codigo:   v.Codigo(),
		Nombre:   v.Nombre(),
		Cantidad: v.Cantidad(),
		Precio:   v.Precio(),
		Total:    v.Total(),
		Fecha:    v.Fecha(),
	}
}

// Servicio 13: registrar una venta.
func registrarVenta(w http.ResponseWriter, r *http.Request) {
	var datos struct {
		Codigo   string `json:"codigo"`
		Cantidad int    `json:"cantidad"`
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Datos JSON incorrectos",
		})
		return
	}

	datos.Codigo = strings.TrimSpace(datos.Codigo)

	if _, err := productos.Buscar(datos.Codigo); err != nil {
		responderJSON(w, http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})
		return
	}

	err := ventas.Registrar(datos.Codigo, datos.Cantidad)

	if err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	lista := ventas.ListarVentas()
	ultimaVenta := lista[len(lista)-1]

	responderJSON(w, http.StatusCreated, map[string]interface{}{
		"mensaje":        "Venta registrada correctamente",
		"venta":          convertirVenta(ultimaVenta),
		"stock_restante": inventario.ConsultarStock(datos.Codigo),
	})
}

// Servicio 14: listar las ventas registradas.
func listarVentas(w http.ResponseWriter, r *http.Request) {
	lista := ventas.ListarVentas()
	respuesta := make([]VentaJSON, 0, len(lista))

	for _, v := range lista {
		respuesta = append(respuesta, convertirVenta(v))
	}

	responderJSON(w, http.StatusOK, respuesta)
}

// Servicio 15: consultar una venta por su identificador.
func consultarVenta(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Identificador de venta incorrecto",
		})
		return
	}

	for _, v := range ventas.ListarVentas() {
		if v.ID() == id {
			responderJSON(w, http.StatusOK, convertirVenta(v))
			return
		}
	}

	responderJSON(w, http.StatusNotFound, map[string]string{
		"error": "Venta no encontrada",
	})
}

// Servicio 16: consultar los ingresos totales.
func consultarIngresos(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, map[string]interface{}{
		"ventas_registradas": ventas.TotalVentasRegistradas(),
		"ingresos_totales":   ventas.TotalIngresos(),
		"moneda":             "USD",
	})
}
