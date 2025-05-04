package main

import (
	"log"
	"os"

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

	// Se configura el logger
	utils_globales.ConfigurarLogger("../utils/loggers/io.log")

	// Se carga el archivo de configuración
	globals.IoConfig = utils_globales.InitConfiguracion[globals.Config]("./utils/config.json")
	log.Println("IO", os.Args[1], "configurado en puerto:", globals.IoConfig.Port_io)

	// Se hace el handshake inicial con el kernel
	utils_globales.EnviarMensaje(globals.IoConfig.Ip_ker, globals.IoConfig.Port_ker, os.Args[1])

	// Se inicia el dispositivo de IO
	utils.IniciarIO(globals.IoConfig.Ip_ker, globals.IoConfig.Port_ker, os.Args[1])
}
