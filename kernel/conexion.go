package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

func manejarConexion(conn net.Conn) {
	defer conn.Close()

	log.Printf("Conexión recibida de %s", conn.RemoteAddr())

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		mensaje := scanner.Text()
		log.Printf("Mensaje recibido: %s", mensaje)

		respuesta := fmt.Sprintf("Hola desde el kernel, recibí: %s\n", mensaje)
		conn.Write([]byte(respuesta))
	}

	log.Printf("Conexión cerrada con %s", conn.RemoteAddr())
}
