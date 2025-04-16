package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

func main() {
	// Dirección del kernel (hardcodeada o leída de config)
	direccionKernel := "127.0.0.1:8080"

	conn, err := net.Dial("tcp", direccionKernel)
	if err != nil {
		log.Fatalf("CPU no se pudo conectar al kernel: %v", err)
	}
	defer conn.Close()

	log.Println("CPU conectada al kernel.")

	// Simula enviar una instrucción o mensaje
	mensaje := "INSTRUCCION_CPU_1"
	fmt.Fprintf(conn, mensaje+"\n")

	// Recibe respuesta
	respuesta, _ := bufio.NewReader(conn).ReadString('\n')
	log.Printf("Respuesta del kernel: %s", respuesta)
}
