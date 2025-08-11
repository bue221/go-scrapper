package main

import (
	"fmt"
	"time"
)

func decirHola() {
	fmt.Println("Hola desde goroutine")
}

func main() {
	go decirHola() // Esto se ejecuta en paralelo
	fmt.Println("Hola desde main")

	time.Sleep(1 * time.Second) // Espera un poco para que la goroutine termine
}