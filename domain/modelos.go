package domain

import (
	"errors"
	"fmt"
)

// ==========================================
// CLASE LIBRO (Encapsulada)
// ==========================================
type Libro struct {
	isbn   string // privado
	titulo string // privado
	autor  string // privado
	genero string // privado
	anio   int    // privado
}

// Constructor con Manejo de Errores
func NuevoLibro(isbn, titulo, autor, genero string, anio int) (*Libro, error) {
	if titulo == "" || autor == "" {
		return nil, errors.New("el título y el autor son obligatorios")
	}
	return &Libro{isbn, titulo, autor, genero, anio}, nil
}

// Getters para leer los datos privados
func (l *Libro) ISBN() string   { return l.isbn }
func (l *Libro) Titulo() string { return l.titulo }
func (l *Libro) Autor() string  { return l.autor }
func (l *Libro) Genero() string { return l.genero }

// Cumpliendo el contrato de la Interfaz
func (l *Libro) Describir() string { return fmt.Sprintf("[%s] %s - %s", l.isbn, l.titulo, l.autor) }
func (l *Libro) ObtenerID() string { return l.isbn }
func (l *Libro) EsDigital() bool   { return true }

// ==========================================
// CLASE USUARIO (Encapsulada)
// ==========================================
type Usuario struct {
	id     string
	nombre string
	email  string
}

func NuevoUsuario(id, nombre, email string) (*Usuario, error) {
	if nombre == "" || email == "" {
		return nil, errors.New("nombre y email son obligatorios")
	}
	return &Usuario{id, nombre, email}, nil
}

// Cumpliendo el contrato de la Interfaz
func (u *Usuario) Describir() string { return fmt.Sprintf("Usuario: %s (%s)", u.nombre, u.email) }
func (u *Usuario) ObtenerID() string { return u.id }
func (u *Usuario) EsDigital() bool   { return false }
