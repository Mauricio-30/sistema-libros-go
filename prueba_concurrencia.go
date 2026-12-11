// Paquete main ejecuta una prueba de estrés para demostrar la concurrencia.
package main

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	url := "http://localhost:8080/libros"

	fmt.Println("🔥 Iniciando 10 peticiones simultáneas...")

	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			body := fmt.Sprintf(`{"titulo": "Libro Concurrente %d", "autor": "Autor %d", "genero": "Prueba", "anio": 2024}`, id, id)

			req, _ := http.NewRequest("POST", url, strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				fmt.Printf("❌ Error en petición %d: %v\n", id, err)
				return
			}
			defer resp.Body.Close()
			fmt.Printf("✅ Petición %d terminó con estado: %d\n", id, resp.StatusCode)
		}(i)
	}

	wg.Wait()
	fmt.Println("🏁 Todas las peticiones terminaron.")
}
