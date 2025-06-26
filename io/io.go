package main

import (
	"log"
	"net/http"
	"os"
	"fmt"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/io/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/io/utils"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

func main() {
	// Revisa que se haya agregado el nombre del dispositivo de IO al iniciar el programa
	if len(os.Args) < 2 {
		log.Println("Uso: ./io [nombre]")
		os.Exit(1) //
	}
	ioName := os.Args[1]

	// Se configura el logger
	utils_globales.ConfigurarLogger("io.log")

	// Se carga el archivo de configuración
	globals.IoConfig = utils_globales.InitConfiguracion[globals.Config]("./utils/config.json")
	log.Println("IO", ioName, "configurado en puerto:", globals.IoConfig.Port_io)

	// Se registra el dispositivo de IO en el kernel haciendo un handshake inicial|
	utils.RegistrarIO(globals.IoConfig.Ip_ker, globals.IoConfig.Port_ker, ioName)

	// Se inicia el servidor HTTP para recibir peticiones del kernel
	log.Printf("IO %s a espera de peticiones en el puerto %d", ioName, globals.IoConfig.Port_io)
	mux := http.NewServeMux()
	mux.HandleFunc("/iniciarIO", utils.IniciarIO)
	serverAddr := fmt.Sprintf(":%d", globals.IoConfig.Port_io) // Crea la dirección del servidor usando el puerto especificado en globals.IoConfig
	err := http.ListenAndServe(serverAddr, mux) // Inicia el servidor HTTP usando la dirección creada
	if err != nil {
		panic(err)
	}
}
