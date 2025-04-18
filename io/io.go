package main

import (
	"github.com/sisoputnfrba/tp-golang/io/globals"
	"github.com/sisoputnfrba/tp-golang/io/utils"
	"log"
)


func main() {
	globals.ClientConfig = utils.InitConfiguracion("./utils/config.json")

	log.Println("Enviando Mensaje al kernel...")
	utils.EnviarMensaje(globals.ClientConfig.Ip_ker, globals.ClientConfig.Port_ker, "INSTRUCCION_CPU_1")
}
