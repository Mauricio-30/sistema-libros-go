package local

import (
	"errors"
	"sistema-libros-go/domain"
	"strings"
	"sync"
)

// Biblioteca administra la colección de libros en memoria de forma segura.
type Biblioteca struct {
	mu          sync.Mutex
	libros      map[string]*domain.Libro
	siguienteID int
}

// NuevaBiblioteca es el constructor. Crea e inicializa la biblioteca.
func NuevaBiblioteca() *Biblioteca {
	return &Biblioteca{
		libros:      make(map[string]*domain.Libro),
		siguienteID: 1,
	}
}

// AgregarLibro añade un nuevo libro a la colección de forma segura.
func (b *Biblioteca) AgregarLibro(nuevo *domain.Libro) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, existe := b.libros[nuevo.ISBN]; existe {
		return errors.New("el libro con ese ISBN ya existe")
	}

	b.libros[nuevo.ISBN] = nuevo
	return nil
}

// ObtenerLibro busca un libro por su ISBN. Retorna el libro y si existe.
func (b *Biblioteca) ObtenerLibro(isbn string) (*domain.Libro, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()

	libro, existe := b.libros[isbn]
	return libro, existe
}

// ListarLibros retorna una lista (slice) de todos los libros.
func (b *Biblioteca) ListarLibros() []*domain.Libro {
	b.mu.Lock()
	defer b.mu.Unlock()

	lista := make([]*domain.Libro, 0)
	for _, l := range b.libros {
		lista = append(lista, l)
	}
	return lista
}

// EliminarLibro borra un libro de la colección. Retorna error si no existe.
func (b *Biblioteca) EliminarLibro(isbn string) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, existe := b.libros[isbn]; !existe {
		return errors.New("libro no encontrado")
	}

	delete(b.libros, isbn)
	return nil
}

// FiltrarPorGenero retorna una lista de libros que coincidan con el género.
func (b *Biblioteca) FiltrarPorGenero(genero string) []*domain.Libro {
	b.mu.Lock()
	defer b.mu.Unlock()

	var filtrados []*domain.Libro
	for _, l := range b.libros {
		if strings.EqualFold(l.Genero, genero) {
			filtrados = append(filtrados, l)
		}
	}
	return filtrados
}

// ContarLibros retorna el número total de libros registrados.
func (b *Biblioteca) ContarLibros() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.libros)
}
