package main

import (
	"log"

	"github.com/sisoputnfrba/tp-golang/cpu/globals"
	"github.com/sisoputnfrba/tp-golang/cpu/utils"
	"github.com/sisoputnfrba/tp-golang/utils/utils_globales"
)

func main() {
	globals.CpuConfig = utils_globales.InitConfiguracion[globals.Config]("./utils/config.json")
	log.Println("CPU configurada con puerto:", globals.CpuConfig.Port_cpu)

	utils.EnviarMensaje(globals.CpuConfig.Ip_mem, globals.CpuConfig.Port_mem, "Hola Memoria, soy CPU")

	// Simula enviar una instrucción o mensaje
	utils.EnviarMensaje(globals.CpuConfig.Ip_ker, globals.CpuConfig.Port_ker, "Hola Kernel, soy CPU")
}
