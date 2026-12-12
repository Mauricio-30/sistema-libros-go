package main

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
)

// LanzarPeticionesSimultaneas envía 10 peticiones POST al mismo tiempo.
func LanzarPeticionesSimultaneas() {
	var wg sync.WaitGroup
	url := "http://localhost:8080/libros"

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
				return
			}
			defer resp.Body.Close()
		}(i)
	}

	wg.Wait()
}
