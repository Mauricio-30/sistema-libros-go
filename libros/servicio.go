package libros

import (
	"errors"
	"sistema-libros-go/domain"
	"strings"
)

// AgregarLibro usa un puntero a un slice y maneja errores
func AgregarLibro(lista *[]domain.Libro, nuevo *domain.Libro) error {
	for _, l := range *lista {
		if l.ISBN() == nuevo.ISBN() {
			return errors.New("error: ya existe un libro con ese ISBN")
		}
	}
	*lista = append(*lista, *nuevo)
	return nil
}

// EliminarLibro usa puntero y maneja error si no lo encuentra
func EliminarLibro(lista *[]domain.Libro, isbn string) error {
	for i, l := range *lista {
		if l.ISBN() == isbn {
			*lista = append((*lista)[:i], (*lista)[i+1:]...)
			return nil
		}
	}
	return errors.New("error: libro no encontrado")
}

// BuscarPorAutor (usa getters)
func BuscarPorAutor(libros []domain.Libro, autor string) []domain.Libro {
	var encontrados []domain.Libro
	for _, l := range libros {
		if strings.EqualFold(l.Autor(), autor) { // <--- Usamos el getter Autor()
			encontrados = append(encontrados, l)
		}
	}
	return encontrados
}

// AgruparPorGenero (usa getters)
func AgruparPorGenero(libros []domain.Libro) map[string][]domain.Libro {
	grupos := make(map[string][]domain.Libro)
	for _, l := range libros {
		grupos[l.Genero()] = append(grupos[l.Genero()], l) // <--- Usamos el getter Genero()
	}
	return grupos
}

// GeneradorISBN (Mantenemos el closure)
func GeneradorISBN() func() string {
	contador := 0
	return func() string {
		contador++
		return "ISBN-" + strings.Repeat("0", 3-len(string(rune(contador)))) + string(rune('0'+contador))
	}
}
