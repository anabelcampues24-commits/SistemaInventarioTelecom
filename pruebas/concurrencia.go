package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

func main() {
	const solicitudes = 10

	var wg sync.WaitGroup

	resultados := make(chan string, solicitudes)

	cliente := &http.Client{
		Timeout: 10 * time.Second,
	}

	inicio := time.Now()

	fmt.Println("======================================")
	fmt.Println(" PRUEBA DE CONCURRENCIA - TELECOM")
	fmt.Println("======================================")

	for i := 1; i <= solicitudes; i++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			respuesta, err := cliente.Get(
				"http://localhost:8081/estado",
			)

			if err != nil {
				resultados <- fmt.Sprintf(
					"Solicitud %d: ERROR - %v", id, err,
				)
				return
			}

			defer respuesta.Body.Close()

			resultados <- fmt.Sprintf(
				"Solicitud %d: HTTP %d",
				id, respuesta.StatusCode,
			)

		}(i)
	}

	wg.Wait()
	close(resultados)

	for resultado := range resultados {
		fmt.Println(resultado)
	}

	fmt.Println("--------------------------------------")
	fmt.Println("Solicitudes ejecutadas:", solicitudes)
	fmt.Println("Tiempo total:", time.Since(inicio))
	fmt.Println("PRUEBA FINALIZADA")
}
