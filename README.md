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
  ```
   ## 🧠 Justificación de Decisiones Técnicas

Para garantizar un código limpio, escalable y seguro, se tomaron las siguientes decisiones de diseño:

1. **Uso de Structs para administrar colecciones (El struct `Biblioteca`):**
   *   *¿Por qué?* En la entrega anterior se identificó como error tener colecciones en variables globales sueltas. Se creó el struct `Biblioteca` en el paquete `local` para encapsular el mapa de libros y centralizar los métodos de acceso (`Agregar`, `Eliminar`, etc.). Esto evita que cualquier parte del código modifique la memoria sin control.

2. **Uso de Punteros (`*Biblioteca`, `*Libro`):**
   *   *¿Por qué?* Se usaron receptores de puntero para evitar copias innecesarias de la estructura en memoria (lo cual es crucial en un servidor web que recibe muchas peticiones). Además, usar punteros asegura que todos los endpoints compartan la misma instancia de la biblioteca, trabajando siempre sobre los datos reales y no sobre copias temporales.

3. **Uso de un Map (`map[string]*domain.Libro`):**
   *   *¿Por qué?* Se eligió un `map` en lugar de un `slice` porque el sistema requiere búsquedas constantes por el `ISBN` del libro. Un mapa ofrece una complejidad algorítmica de O(1) para búsquedas, lo que hace que los servicios `GET /libros/{isbn}`, `PUT` y `DELETE` sean extremadamente rápidos y eficientes.

4. **Manejo Estricto de Errores (Sin `_`):**
   *   *¿Por qué?* Siguiendo las correcciones anteriores, no se descarta ningún error con `_`. Los constructores (`NuevoLibro`) y los setters (`ActualizarDatos`) validan la información y retornan `error`. La capa de la API captura estos errores con `if err != nil` y responde con los códigos HTTP correctos (400 Bad Request, 404 Not Found, 409 Conflict).

5. **Uso de `sync.Mutex` (Concurrencia):**
   *   *¿Por qué?* Al ser una API web, múltiples peticiones pueden llegar al mismo tiempo (goroutines). Si dos peticiones intentan escribir en el mapa a la vez, el programa colapsaría (error de *concurrent map writes*). El `sync.Mutex` actúa como un candado: bloquea el mapa mientras se escribe o lee, garantizando la integridad de los datos bajo alta demanda.
## 🔌 Endpoints de la API (8 Servicios Web)

El sistema cuenta con los siguientes servicios web que responden en formato JSON:

1. `GET /libros` - Listar todos los libros.
2. `POST /libros` - Crear un nuevo libro (JSON).
3. `GET /libros/{isbn}` - Buscar un libro específico por su ISBN.
4. `PUT /libros/{isbn}` - Actualizar los datos de un libro.
5. `DELETE /libros/{isbn}` - Eliminar un libro de la biblioteca.
6. `GET /libros?genero={genero}` - Filtrar libros por su género literario.
7. `GET /estadisticas` - Obtener el número total de libros registrados.
8. `POST /usuarios` - Registrar un usuario en el sistema.

## 🧪 Pruebas y Concurrencia

*   **Pruebas Unitarias y de Servicios:** Se implementaron pruebas automatizadas en `pruebas_test.go` usando `go test`. Esto verifica la lógica de la biblioteca y las respuestas HTTP.
*   **Concurrencia:** El sistema está protegido con `sync.Mutex` (en la estructura `Biblioteca`) para evitar condiciones de carrera. Se incluye un script (`prueba_concurrencia.go`) que lanza 10 peticiones simultáneas para demostrar que el sistema mantiene la integridad de los datos bajo alta demanda. 