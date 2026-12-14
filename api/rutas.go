package api

import (
	"encoding/json"
	"net/http"

	"inventariotelecom/inventario"
	"inventariotelecom/productos"
)

// ProductoJSON permite intercambiar datos en formato JSON
// sin modificar la encapsulacion del modulo productos.
type ProductoJSON struct {
	Codigo string  `json:"codigo"`
	Nombre string  `json:"nombre"`
	Precio float64 `json:"precio"`
}

// registrarRutas configura los servicios web.

func registrarRutas(mux *http.ServeMux) {
	// Servicios de productos.
	mux.HandleFunc("GET /productos", listarProductos)
	mux.HandleFunc("POST /productos", registrarProducto)
	mux.HandleFunc("PUT /productos/{codigo}", actualizarProducto)
	mux.HandleFunc("DELETE /productos/{codigo}", eliminarProducto)

	// Servicios de inventario.
	mux.HandleFunc("POST /inventario/entrada", registrarEntrada)
	mux.HandleFunc("POST /inventario/salida", registrarSalida)
	mux.HandleFunc("GET /inventario/stock/{codigo}", consultarStock)
	mux.HandleFunc("GET /inventario/movimientos", consultarMovimientos)

	// Servicios de proveedores.
	mux.HandleFunc("POST /proveedores", registrarProveedor)
	mux.HandleFunc("GET /proveedores", listarProveedores)
	mux.HandleFunc("PUT /proveedores/{ruc}", actualizarProveedor)
	mux.HandleFunc("DELETE /proveedores/{ruc}", eliminarProveedor)

	// Servicios de ventas.
	mux.HandleFunc("POST /ventas", registrarVenta)
	mux.HandleFunc("GET /ventas", listarVentas)
	mux.HandleFunc("GET /ventas/{id}", consultarVenta)
	mux.HandleFunc("GET /ventas/ingresos", consultarIngresos)

	// Servicios de reportes.
	mux.HandleFunc("GET /reportes/inventario", reporteInventario)
	mux.HandleFunc("GET /reportes/ventas", reporteVentas)
	mux.HandleFunc("GET /reportes/stock-bajo", reporteStockBajo)
	mux.HandleFunc("GET /reportes/movimientos", reporteMovimientos)

	// Servicios de usuarios y roles.
	mux.HandleFunc("POST /usuarios", registrarUsuario)
	mux.HandleFunc("GET /usuarios", listarUsuarios)
	mux.HandleFunc("GET /usuarios/roles", listarRoles)
	mux.HandleFunc("PUT /usuarios/{nombre}/rol", actualizarRol)
}

// Servicio 1: consultar todos los productos.
func listarProductos(w http.ResponseWriter, r *http.Request) {
	lista := productos.ListarProductos()
	respuesta := make([]ProductoJSON, 0, len(lista))

	for _, p := range lista {
		respuesta = append(respuesta, ProductoJSON{
			Codigo: p.Codigo(),
			Nombre: p.Nombre(),
			Precio: p.Precio(),
		})
	}

	responderJSON(w, http.StatusOK, respuesta)
}

// Servicio 2: registrar un nuevo producto.
func registrarProducto(w http.ResponseWriter, r *http.Request) {
	var p ProductoJSON

	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Datos JSON incorrectos",
		})
		return
	}

	err := productos.Registrar(p.Codigo, p.Nombre, p.Precio)

	if err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	responderJSON(w, http.StatusCreated, map[string]string{
		"mensaje": "Producto registrado correctamente",
	})
}

// Servicio 3: actualizar el precio de un producto.
func actualizarProducto(w http.ResponseWriter, r *http.Request) {
	codigo := r.PathValue("codigo")

	var datos struct {
		Precio float64 `json:"precio"`
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Datos JSON incorrectos",
		})
		return
	}

	producto, err := productos.Buscar(codigo)

	if err != nil {
		responderJSON(w, http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})
		return
	}

	if err := producto.SetPrecio(datos.Precio); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	responderJSON(w, http.StatusOK, map[string]string{
		"mensaje": "Producto actualizado correctamente",
	})
}

// Servicio 4: eliminar un producto.

func eliminarProducto(w http.ResponseWriter, r *http.Request) {
	codigo := r.PathValue("codigo")

	if inventario.ConsultarStock(codigo) > 0 {
		responderJSON(w, http.StatusConflict, map[string]string{
			"error": "No se puede eliminar un producto con stock disponible",
		})
		return
	}

	if !productos.EliminarProducto(codigo) {
		responderJSON(w, http.StatusNotFound, map[string]string{
			"error": "Producto no encontrado",
		})
		return
	}

	responderJSON(w, http.StatusOK, map[string]string{
		"mensaje": "Producto eliminado correctamente",
	})
}
