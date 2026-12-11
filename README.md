# Sistema de Gestión de Libros (API Web con Concurrencia)

Proyecto final que implementa un sistema de gestión de libros en Go, aplicando POO, concurrencia y servicios web con JSON.

## 📊 Diagrama de Clases (Arquitectura)

A continuación se muestra la arquitectura del sistema, dividida en paquetes:

```mermaid
classDiagram
    %% Paquete API
    class Servidor {
        +Biblioteca *local.Biblioteca
        +Iniciar()
        +ManejarLibros(w, r)
        +ManejarLibroPorID(w, r)
    }

    %% Paquete Local (Base de Datos)
    class Biblioteca {
        -mu sync.Mutex
        -libros map[string]*domain.Libro
        -siguienteID int
        +NuevaBiblioteca() *Biblioteca
        +AgregarLibro(nuevo *domain.Libro) error
        +ObtenerLibro(isbn string) (*domain.Libro, bool)
        +ListarLibros() []*domain.Libro
        +EliminarLibro(isbn string) error
    }

    %% Paquete Domain (Entidades)
    class Libro {
        +ISBN string
        +Titulo string
        +Autor string
        +Genero string
        +Anio int
        +NuevoLibro(isbn, titulo, autor, genero string, anio int) (*Libro, error)
        +ActualizarDatos(titulo, autor, genero string, anio int) error
        +Describir() string
        +ObtenerID() string
        +EsDigital() bool
    }

    class ItemBiblioteca {
        <<interface>>
        +Describir() string
        +ObtenerID() string
        +EsDigital() bool
    }

    %% Relaciones
    Servidor --> Biblioteca : Usa
    Biblioteca --> Libro : Administra
    Libro ..|> ItemBiblioteca : Implementa
    