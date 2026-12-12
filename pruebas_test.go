package main

import (
	"net/http"
	"net/http/httptest"
	"sistema-libros-go/api"
	"sistema-libros-go/domain"
	"strings"
	"testing"
)

// PRUEBA UNITARIA: Verifica que la biblioteca guarde los libros.
func TestAgregarLibro(t *testing.T) {
	s := api.NuevoServidor()
	libro, err := domain.NuevoLibro("ISBN-TEST", "Libro de Prueba", "Autor Test", "Prueba", 2024)
	if err != nil {
		t.Fatalf("Error al crear libro: %v", err)
	}
	err = s.Biblio.AgregarLibro(libro)
	if err != nil {
		t.Fatalf("Error al agregar libro: %v", err)
	}
	_, existe := s.Biblio.ObtenerLibro("ISBN-TEST")
	if !existe {
		t.Errorf("El libro no se encontró en la biblioteca")
	}
}

// PRUEBA DE SERVICIO: Simula una petición HTTP GET a /libros
func TestServicioGetLibros(t *testing.T) {
	s := api.NuevoServidor()
	req, _ := http.NewRequest("GET", "/libros", nil)
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(s.ManejarLibros)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("El servidor devolvió un código incorrecto: %v", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "[") {
		t.Errorf("La respuesta no es un JSON válido")
	}
}

// PRUEBA DE CONCURRENCIA: Llama a la función de estrés
func TestConcurrencia(t *testing.T) {
	// Solo verificamos que la función no cause un pánico
	LanzarPeticionesSimultaneas()
}
