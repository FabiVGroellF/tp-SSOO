package main

import (
	"os"
	"log"

	"github.com/sisoputnfrba/tp-golang/io/globals"
	"github.com/sisoputnfrba/tp-golang/io/utils"
	"github.com/sisoputnfrba/tp-golang/utils/utils_globales"
)

func main() {
	if len(os.Args) < 2 {
		log.Println("Uso: ./io [nombre]")
		os.Exit(1) //
	}

	globals.IoConfig = utils_globales.InitConfiguracion[globals.Config]("./utils/config.json")
	log.Println("IO", os.Args[1], "configurado en puerto:", globals.IoConfig.Port_io)

	utils.EnviarMensaje(globals.IoConfig.Ip_ker, globals.IoConfig.Port_ker, os.Args[1])

}
