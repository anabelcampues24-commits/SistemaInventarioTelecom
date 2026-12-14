package api

import (
	"encoding/json"
	"net/http"

	"inventariotelecom/proveedores"
)

// ProveedorJSON permite intercambiar informacion
// de proveedores mediante servicios web.
type ProveedorJSON struct {
	RUC      string `json:"ruc"`
	Nombre   string `json:"nombre"`
	Telefono string `json:"telefono"`
}

// Servicio 9: registrar un proveedor.
func registrarProveedor(w http.ResponseWriter, r *http.Request) {
	var datos ProveedorJSON

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Datos JSON incorrectos",
		})
		return
	}

	err := proveedores.Registrar(
		datos.RUC,
		datos.Nombre,
		datos.Telefono,
	)

	if err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	responderJSON(w, http.StatusCreated, map[string]string{
		"mensaje": "Proveedor registrado correctamente",
	})
}

// Servicio 10: listar proveedores registrados.
func listarProveedores(w http.ResponseWriter, r *http.Request) {
	lista := proveedores.ListarProveedores()
	respuesta := make([]ProveedorJSON, 0, len(lista))

	for _, p := range lista {
		respuesta = append(respuesta, ProveedorJSON{
			RUC:      p.RUC(),
			Nombre:   p.Nombre(),
			Telefono: p.Telefono(),
		})
	}

	responderJSON(w, http.StatusOK, respuesta)
}

// Servicio 11: actualizar el telefono del proveedor.
func actualizarProveedor(w http.ResponseWriter, r *http.Request) {
	ruc := r.PathValue("ruc")

	var datos struct {
		Telefono string `json:"telefono"`
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Datos JSON incorrectos",
		})
		return
	}

	proveedor, err := proveedores.Buscar(ruc)

	if err != nil {
		responderJSON(w, http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})
		return
	}

	if err := proveedor.SetTelefono(datos.Telefono); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	responderJSON(w, http.StatusOK, map[string]string{
		"mensaje": "Proveedor actualizado correctamente",
	})
}

// Servicio 12: eliminar un proveedor.
func eliminarProveedor(w http.ResponseWriter, r *http.Request) {
	ruc := r.PathValue("ruc")

	if !proveedores.EliminarProveedor(ruc) {
		responderJSON(w, http.StatusNotFound, map[string]string{
			"error": "Proveedor no encontrado",
		})
		return
	}

	responderJSON(w, http.StatusOK, map[string]string{
		"mensaje": "Proveedor eliminado correctamente",
	})
}
