package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"inventariotelecom/inventario"
	"inventariotelecom/productos"
)

// MovimientoJSON representa los datos recibidos mediante la API.
type MovimientoJSON struct {
	Codigo   string `json:"codigo"`
	Cantidad int    `json:"cantidad"`
}

// Servicio 5: registrar entrada de mercaderia.
func registrarEntrada(w http.ResponseWriter, r *http.Request) {
	var datos MovimientoJSON

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Datos JSON incorrectos",
		})
		return
	}

	datos.Codigo = strings.TrimSpace(datos.Codigo)

	// Verificar que el producto exista en el catalogo.
	if _, err := productos.Buscar(datos.Codigo); err != nil {
		responderJSON(w, http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})
		return
	}

	err := inventario.IngresarMercaderia(
		datos.Codigo, datos.Cantidad,
	)

	if err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	responderJSON(w, http.StatusCreated, map[string]interface{}{
		"mensaje": "Entrada registrada correctamente",
		"codigo":  datos.Codigo,
		"stock":   inventario.ConsultarStock(datos.Codigo),
	})
}

// Servicio 6: registrar salida de mercaderia.
func registrarSalida(w http.ResponseWriter, r *http.Request) {
	var datos MovimientoJSON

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

	err := inventario.RetirarMercaderia(
		datos.Codigo, datos.Cantidad,
	)

	if err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	responderJSON(w, http.StatusOK, map[string]interface{}{
		"mensaje": "Salida registrada correctamente",
		"codigo":  datos.Codigo,
		"stock":   inventario.ConsultarStock(datos.Codigo),
	})
}

// Servicio 7: consultar stock disponible.
func consultarStock(w http.ResponseWriter, r *http.Request) {
	codigo := strings.TrimSpace(r.PathValue("codigo"))

	producto, err := productos.Buscar(codigo)

	if err != nil {
		responderJSON(w, http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})
		return
	}

	responderJSON(w, http.StatusOK, map[string]interface{}{
		"codigo": codigo,
		"nombre": producto.Nombre(),
		"stock":  inventario.ConsultarStock(codigo),
	})
}

// Servicio 8: consultar historial de movimientos.
func consultarMovimientos(w http.ResponseWriter, r *http.Request) {
	movimientos := inventario.ConsultarMovimientos()

	responderJSON(w, http.StatusOK, movimientos)
}
