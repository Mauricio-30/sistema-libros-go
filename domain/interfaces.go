package domain

import "fmt"

// 1. EL CONTRATO BASE
type Entidad interface {
	Describir() string
	ObtenerID() string
}

// 2. INCROSTACIÓN DE INTERFACES
type ItemBiblioteca interface {
	Entidad // <--- Aquí está la incrustación
	EsDigital() bool
}

// 3. LA FUNCIÓN POLIMÓRFICA
func MostrarInformacion(item ItemBiblioteca) {
	fmt.Printf("%s | ¿Es digital?: %v\n", item.Describir(), item.EsDigital())
}
