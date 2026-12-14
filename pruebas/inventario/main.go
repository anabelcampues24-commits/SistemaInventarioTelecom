package main

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

func main() {
	const solicitudes = 10

	var wg sync.WaitGroup

	resultados := make(chan int, solicitudes)

	cliente := &http.Client{
		Timeout: 10 * time.Second,
	}

	fmt.Println("======================================")
	fmt.Println(" PRUEBA CONCURRENTE DE INVENTARIO")
	fmt.Println("======================================")

	for i := 1; i <= solicitudes; i++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			datos := `{"codigo":"TEST001","cantidad":5}`

			respuesta, err := cliente.Post(
				"http://localhost:8081/inventario/entrada",
				"application/json",
				strings.NewReader(datos),
			)

			if err != nil {
				fmt.Printf("Solicitud %d: ERROR %v\n", id, err)
				resultados <- 0
				return
			}

			defer respuesta.Body.Close()

			fmt.Printf("Solicitud %d: HTTP %d\n",
				id, respuesta.StatusCode)

			if respuesta.StatusCode >= 200 &&
				respuesta.StatusCode < 300 {
				resultados <- 1
			} else {
				resultados <- 0
			}
		}(i)
	}

	wg.Wait()
	close(resultados)

	exitosas := 0

	for resultado := range resultados {
		exitosas += resultado
	}

	fmt.Println("--------------------------------------")
	fmt.Println("Solicitudes ejecutadas:", solicitudes)
	fmt.Println("Solicitudes exitosas:", exitosas)
	fmt.Println("Unidades ingresadas esperadas:", exitosas*5)
	fmt.Println("PRUEBA FINALIZADA")
}
