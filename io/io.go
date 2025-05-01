package main

import (
	"log"
	"os"

	"github.com/sisoputnfrba/tp-golang/io/globals"
	"github.com/sisoputnfrba/tp-golang/io/utils"
	"github.com/sisoputnfrba/tp-golang/utils/utils_globales"
)

func main() {
	if len(os.Args) < 2 {
		log.Println("Uso: ./io [nombre]")
		os.Exit(1) //
	}

	utils_globales.ConfigurarLogger("../utils/loggers/io.log")
	globals.IoConfig = utils_globales.InitConfiguracion[globals.Config]("./utils/config.json")
	log.Println("IO", os.Args[1], "configurado en puerto:", globals.IoConfig.Port_io)

	utils_globales.EnviarMensaje(globals.IoConfig.Ip_ker, globals.IoConfig.Port_ker, os.Args[1])
	utils.IniciarIO(globals.IoConfig.Ip_ker, globals.IoConfig.Port_ker, os.Args[1])
}
