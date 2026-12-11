package local

import (
	"errors"
	"sistema-libros-go/domain"
	"sync"
)

type Biblioteca struct {
	mu          sync.Mutex
	libros      map[string]*domain.Libro
	siguienteID int
}

func NuevaBiblioteca() *Biblioteca {
	return &Biblioteca{
		libros:      make(map[string]*domain.Libro),
		siguienteID: 1,
	}
}

func (b *Biblioteca) AgregarLibro(nuevo *domain.Libro) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, existe := b.libros[nuevo.ISBN]; existe {
		return errors.New("el libro con ese ISBN ya existe")
	}
	b.libros[nuevo.ISBN] = nuevo
	return nil
}

func (b *Biblioteca) ObtenerLibro(isbn string) (*domain.Libro, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	libro, existe := b.libros[isbn]
	return libro, existe
}

func (b *Biblioteca) ListarLibros() []*domain.Libro {
	b.mu.Lock()
	defer b.mu.Unlock()
	lista := make([]*domain.Libro, 0)
	for _, l := range b.libros {
		lista = append(lista, l)
	}
	return lista
}

func (b *Biblioteca) EliminarLibro(isbn string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, existe := b.libros[isbn]; !existe {
		return errors.New("libro no encontrado")
	}
	delete(b.libros, isbn)
	return nil
}
