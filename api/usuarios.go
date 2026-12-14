package api

import (
	"encoding/json"
	"net/http"
	"sort"

	"inventariotelecom/usuarios"
)

// UsuarioJSON representa los datos de un usuario
// para su intercambio mediante servicios web.
type UsuarioJSON struct {
	Nombre string `json:"nombre"`
	Rol    string `json:"rol"`
}

// Servicio 21: registrar un usuario.
func registrarUsuario(w http.ResponseWriter, r *http.Request) {
	var datos UsuarioJSON

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Datos JSON incorrectos",
		})
		return
	}

	err := usuarios.Registrar(datos.Nombre, datos.Rol)

	if err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	responderJSON(w, http.StatusCreated, map[string]string{
		"mensaje": "Usuario registrado correctamente",
	})
}

// Servicio 22: consultar los usuarios registrados.
func listarUsuarios(w http.ResponseWriter, r *http.Request) {
	lista := usuarios.ListarUsuarios()
	respuesta := make([]UsuarioJSON, 0, len(lista))

	for _, u := range lista {
		respuesta = append(respuesta, UsuarioJSON{
			Nombre: u.Nombre(),
			Rol:    u.Rol(),
		})
	}

	sort.Slice(respuesta, func(i, j int) bool {
		return respuesta[i].Nombre < respuesta[j].Nombre
	})

	responderJSON(w, http.StatusOK, respuesta)
}

// Servicio 23: consultar los roles disponibles.
func listarRoles(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, map[string]interface{}{
		"roles_disponibles": usuarios.ListarRoles(),
	})
}

// Servicio 24: actualizar el rol de un usuario.
func actualizarRol(w http.ResponseWriter, r *http.Request) {
	nombre := r.PathValue("nombre")

	var datos struct {
		Rol string `json:"rol"`
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Datos JSON incorrectos",
		})
		return
	}

	usuario, err := usuarios.Buscar(nombre)

	if err != nil {
		responderJSON(w, http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})
		return
	}

	if err := usuario.SetRol(datos.Rol); err != nil {
		responderJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	responderJSON(w, http.StatusOK, map[string]string{
		"mensaje": "Rol actualizado correctamente",
		"nombre":  usuario.Nombre(),
		"rol":     usuario.Rol(),
	})
}
