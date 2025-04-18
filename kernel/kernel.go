package main

import (
	"fmt"
	"log"
	"net"
)

func main() {
	fmt.Println("Inicializando Kernel ...")

	config := leerConfig("kernel.config")
	validarConfig(config, []string{"PUERTO_ESCUCHA"})

	log.Println("Archivo de configuracion leido:", config)
	
	puerto := config["PUERTO_ESCUCHA"]
	direccion := fmt.Sprintf(":%s", puerto)

	listener, err := net.Listen("tcp", direccion)
	if err != nil {
		log.Fatalf("Error al escuchar en el puerto: %v \n %s", puerto, err)
	}
	defer listener.Close()

	log.Printf("Kernel escuchando en %s...", direccion)
	
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error al aceptar la conexion: %v", err)
			continue
		}
		go manejarConexion(conn)
	}

}	
