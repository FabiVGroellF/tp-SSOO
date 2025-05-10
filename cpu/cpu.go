package main

import (
	"log"
	"os"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/cpu/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

func main() {
	if len(os.Args) < 2 {
		log.Println("Uso: ./cpu [identificador]")
		os.Exit(1) //
	}
	id := os.Args[1]
	utils_globales.ConfigurarLogger("../utils/loggers/cpu_" + id + ".log")

	globals.CpuConfig = utils_globales.InitConfiguracion[globals.Config]("./utils/config.json")
	log.Println("CPU configurada con puerto:", globals.CpuConfig.Port_cpu)

	utils_globales.EnviarMensaje(globals.CpuConfig.Ip_mem, globals.CpuConfig.Port_mem, "Hola Memoria, soy CPU")

	// Simula enviar una instrucción o mensaje
	utils_globales.EnviarMensaje(globals.CpuConfig.Ip_ker, globals.CpuConfig.Port_ker, "Hola Kernel, soy CPU")
}
