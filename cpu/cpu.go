package main

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/cpu/globals"
	"github.com/sisoputnfrba/tp-golang/cpu/utils"
)

func main() {
	globals.ClientConfig = utils.InitConfiguracion("./utils/config.json")
	log.Println("CPU configurada con puerto:", globals.ClientConfig.Port_cpu)

	utils.EnviarMensaje(globals.ClientConfig.Ip_mem, globals.ClientConfig.Port_mem, "Hola Memoria, soy CPU")

	// Simula enviar una instrucción o mensaje
	utils.EnviarMensaje(globals.ClientConfig.Ip_ker, globals.ClientConfig.Port_ker, "Hola Kernel, soy CPU")
}
