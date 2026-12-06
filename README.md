# Sistema de Gestión de Libros Electrónicos (POO e Interfaces)

Proyecto desarrollado en Go aplicando los principios de Programación Orientada a Objetos, Interfaces, Polimorfismo y Encapsulación (Unidad 3).

## 🏗️ Diagrama de Clases (UML)

A continuación se muestra la relación entre las interfaces y las estructuras del sistema:

```mermaid
classDiagram
    %% Interfaces
    class Entidad {
        <<interface>>
        +Describir() string
        +ObtenerID() string
    }
    
    class ItemBiblioteca {
        <<interface>>
        +EsDigital() bool
    }

    %% Relación de Incrustación
    Entidad <|-- ItemBiblioteca : Incrusta

    %% Clases
    class Libro {
        -string isbn
        -string titulo
        -string autor
        -string genero
        -int anio
        +Libro(isbn, titulo, autor, genero, anio)
        +Describir() string
        +ObtenerID() string
        +EsDigital() bool
    }

    class Usuario {
        -string id
        -string nombre
        -string email
        +Usuario(id, nombre, email)
        +Describir() string
        +ObtenerID() string
        +EsDigital() bool
    }

    %% Relaciones de Implementación
    ItemBiblioteca <|.. Libro : Implementa
    ItemBiblioteca <|.. Usuario : Implementa