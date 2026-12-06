package main

import (
	"fmt"
	"sistema-libros-go/domain"
	"sistema-libros-go/libros"
	"sistema-libros-go/utils"
)

func main() {
	listaLibros := []domain.Libro{}
	generarISBN := libros.GeneradorISBN()

	for {
		fmt.Println("\n=== SISTEMA DE GESTIÓN (POO E INTERFACES) ===")
		fmt.Println("1. Registrar libro")
		fmt.Println("2. Listar libros")
		fmt.Println("3. DEMOSTRAR POLIMORFISMO")
		fmt.Println("0. Salir")
		fmt.Print("Opción: ")

		opcion, ok := utils.LeerEntero("")
		if !ok {
			continue
		}

		switch opcion {
		case 1:
			titulo, _ := utils.LeerTexto("Título: ")
			autor, _ := utils.LeerTexto("Autor: ")
			genero, _ := utils.LeerTexto("Género: ")
			anio, _ := utils.LeerEntero("Año: ")

			nuevo, err := domain.NuevoLibro(generarISBN(), titulo, autor, genero, anio)
			if err != nil {
				fmt.Println("❌ Error:", err)
				continue
			}

			err = libros.AgregarLibro(&listaLibros, nuevo)
			if err != nil {
				fmt.Println("❌", err)
			} else {
				fmt.Println("✅ Libro registrado con código:", nuevo.ISBN())
			}

		case 2:
			fmt.Println("\n--- LISTA DE LIBROS ---")
			for _, l := range listaLibros {
				fmt.Println(l.Describir())
			}

		case 3:
			fmt.Println("\n--- DEMOSTRACIÓN DE POLIMORFISMO ---")
			libroPrueba, _ := domain.NuevoLibro("TEST-01", "Hackeo Ético", "Kevin Mitnick", "Tecnología", 2002)
			usuarioPrueba, _ := domain.NuevoUsuario("USER-01", "Mauricio", "mauricio@uni.edu")

			fmt.Println("Demostrando con un Libro:")
			domain.MostrarInformacion(libroPrueba)

			fmt.Println("Demostrando con un Usuario:")
			domain.MostrarInformacion(usuarioPrueba)

		case 0:
			fmt.Println("👋 ¡Hasta luego!")
			return
		}
	}
}
