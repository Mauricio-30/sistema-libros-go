package domain

import (
	"errors"
	"fmt"
)

// Libro representa un libro en el sistema.
// Usamos mayúsculas para que el paquete JSON pueda leer los campos.
type Libro struct {
	ISBN   string `json:"isbn"`
	Titulo string `json:"titulo"`
	Autor  string `json:"autor"`
	Genero string `json:"genero"`
	Anio   int    `json:"anio"`
}

// NuevoLibro es el constructor con manejo de errores.
func NuevoLibro(isbn, titulo, autor, genero string, anio int) (*Libro, error) {
	if titulo == "" || autor == "" {
		return nil, errors.New("el título y el autor son obligatorios")
	}
	return &Libro{isbn, titulo, autor, genero, anio}, nil
}

// Getters (por si los necesitas para la interfaz)
func (l *Libro) ObtenerID() string { return l.ISBN }
func (l *Libro) Describir() string { return fmt.Sprintf("[%s] %s - %s", l.ISBN, l.Titulo, l.Autor) }
func (l *Libro) EsDigital() bool   { return true }

// Usuario
type Usuario struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Email  string `json:"email"`
}

// ActualizarDatos es un Setter que valida los datos antes de asignarlos.
func (l *Libro) ActualizarDatos(titulo, autor, genero string, anio int) error {
	if titulo == "" || autor == "" {
		return errors.New("el título y el autor no pueden estar vacíos")
	}
	if anio < 0 {
		return errors.New("el año no puede ser negativo")
	}
	l.Titulo = titulo
	l.Autor = autor
	l.Genero = genero
	l.Anio = anio
	return nil
}
