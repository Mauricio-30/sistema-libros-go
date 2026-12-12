package main

import (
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
			body := `{"titulo": "Libro Concurrente", "autor": "Autor", "genero": "Prueba", "anio": 2024}`
			req, _ := http.NewRequest("POST", url, strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			client := &http.Client{}
			resp, err := client.Do(req)
			if err == nil {
				resp.Body.Close()
			}
		}(i)
	}
	wg.Wait()
}
