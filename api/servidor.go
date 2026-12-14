package api

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

// IniciarServidor permite ejecutar los servicios web REST.
func IniciarServidor() error {
	mux := http.NewServeMux()

	// Servicio de verificacion del estado del sistema.
	estado := func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, map[string]string{
			"estado":  "activo",
			"sistema": "Sistema de Inventario Telecom",
		})
	}

	mux.HandleFunc("GET /estado", estado)
	mux.HandleFunc("GET /salud", estado)

	// Registrar los 24 servicios web.
	registrarRutas(mux)

	// Sincronizacion de las operaciones concurrentes.
	var mutex sync.Mutex

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		defer mutex.Unlock()

		mux.ServeHTTP(w, r)
	})

	// Configuracion del servidor HTTP.
	servidor := &http.Server{
		Addr:              "127.0.0.1:8081",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Verificar que el puerto este disponible.
	listener, err := net.Listen("tcp", servidor.Addr)

	if err != nil {
		return fmt.Errorf(
			"no se pudo iniciar el servidor: %w", err,
		)
	}

	fmt.Println("==========================================")
	fmt.Println(" SISTEMA DE INVENTARIO TELECOM")
	fmt.Println(" Servidor web iniciado correctamente")
	fmt.Println(" Direccion: http://localhost:8081")
	fmt.Println(" Servicios web disponibles: 24")
	fmt.Println(" Sincronizacion Mutex: habilitada")
	fmt.Println("==========================================")

	return servidor.Serve(listener)
}

// responderJSON convierte los datos al formato JSON.
func responderJSON(w http.ResponseWriter, estado int, datos interface{}) {
	w.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	w.WriteHeader(estado)

	if err := json.NewEncoder(w).Encode(datos); err != nil {
		fmt.Println("Error al generar respuesta JSON:", err)
	}
}
