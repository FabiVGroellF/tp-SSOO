package main

import (
	"os"
	"log"

	"github.com/sisoputnfrba/tp-golang/io/globals"
	"github.com/sisoputnfrba/tp-golang/io/utils"
)

func main() {
	if len(os.Args) < 2 {
		log.Println("Uso: ./io [nombre]")
		os.Exit(1) //
	}

	globals.ClientConfig = utils.InitConfiguracion("./utils/config.json")
	log.Println("IO", os.Args[1], "configurado en puerto:", globals.ClientConfig.Port_io)

	utils.EnviarMensaje(globals.ClientConfig.Ip_ker, globals.ClientConfig.Port_ker, os.Args[1])

}
