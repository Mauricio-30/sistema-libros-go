package main

import "sistema-libros-go/api"

func main() {
	// Creamos e iniciamos el servidor
	servidor := api.NuevoServidor()
	servidor.Iniciar()
}
