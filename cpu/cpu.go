package main

import (
	"log"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/cpu/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

func main() {
	utils_globales.ConfigurarLogger("../utils/loggers/cpu.log")

	globals.CpuConfig = utils_globales.InitConfiguracion[globals.Config]("./utils/config.json")
	log.Println("CPU configurada con puerto:", globals.CpuConfig.Port_cpu)

	utils_globales.EnviarMensaje(globals.CpuConfig.Ip_mem, globals.CpuConfig.Port_mem, "Hola Memoria, soy CPU")

	// Simula enviar una instrucción o mensaje
	utils_globales.EnviarMensaje(globals.CpuConfig.Ip_ker, globals.CpuConfig.Port_ker, "Hola Kernel, soy CPU")
}
