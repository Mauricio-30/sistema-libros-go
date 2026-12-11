package api

import (
	"encoding/json"
	"net/http"
	"sistema-libros-go/domain"
	"sistema-libros-go/local"
	"strings"
)

// Servidor maneja las peticiones HTTP.
type Servidor struct {
	Biblio *local.Biblioteca
}

// NuevoServidor inicializa el servidor.
func NuevoServidor() *Servidor {
	return &Servidor{
		Biblio: local.NuevaBiblioteca(),
	}
}

// Iniciar levanta el servidor en el puerto 8080.
func (s *Servidor) Iniciar() {
	http.HandleFunc("/libros", s.ManejarLibros)      // GET y POST
	http.HandleFunc("/libros/", s.ManejarLibroPorID) // GET, PUT y DELETE
	http.ListenAndServe(":8080", nil)
}

// ManejarLibros procesa las peticiones a /libros
func (s *Servidor) ManejarLibros(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodGet {
		libros := s.Biblio.ListarLibros()
		json.NewEncoder(w).Encode(libros)
		return
	}

	if r.Method == http.MethodPost {
		var input struct {
			Titulo string `json:"titulo"`
			Autor  string `json:"autor"`
			Genero string `json:"genero"`
			Anio   int    `json:"anio"`
		}

		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "JSON inválido", http.StatusBadRequest)
			return
		}

		isbn := "ISBN-" + input.Titulo
		nuevoLibro, err := domain.NuevoLibro(isbn, input.Titulo, input.Autor, input.Genero, input.Anio)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := s.Biblio.AgregarLibro(nuevoLibro); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(nuevoLibro)
		return
	}

	http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
}

// ManejarLibroPorID procesa GET, PUT y DELETE para un ISBN.
func (s *Servidor) ManejarLibroPorID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	isbn := strings.TrimPrefix(r.URL.Path, "/libros/")

	switch r.Method {
	case http.MethodGet:
		libro, existe := s.Biblio.ObtenerLibro(isbn)
		if !existe {
			http.Error(w, "Libro no encontrado", http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(libro)

	case http.MethodDelete:
		if err := s.Biblio.EliminarLibro(isbn); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	case http.MethodPut:
		var input struct {
			Titulo string `json:"titulo"`
			Autor  string `json:"autor"`
			Genero string `json:"genero"`
			Anio   int    `json:"anio"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "JSON inválido", http.StatusBadRequest)
			return
		}

		libro, existe := s.Biblio.ObtenerLibro(isbn)
		if !existe {
			http.Error(w, "Libro no encontrado", http.StatusNotFound)
			return
		}

		// Usamos el SETTER validado que agregamos en modelos.go
		if err := libro.ActualizarDatos(input.Titulo, input.Autor, input.Genero, input.Anio); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		json.NewEncoder(w).Encode(libro)

	default:
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
	}
}
