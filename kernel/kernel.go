package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/utils"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

func main() {
	utils_globales.ConfigurarLogger("kernel.log")

	globals.KernelConfig = utils_globales.InitConfiguracion[globals.Config]("./utils/config.json")

	utils_globales.EnviarMensaje(globals.KernelConfig.Ip_mem, globals.KernelConfig.Port_mem, "Hola Memoria, soy Kernel")
	//TODO Borrar esta linea cuando se implemente el handshake de memoria, este esta para probar la carga del pseudocodigo
	utils.CargarCodigo(globals.KernelConfig.Ip_mem, globals.KernelConfig.Port_mem)

	puerto_kernel := strconv.Itoa(globals.KernelConfig.Port_ker)
	log.Println("Kernel escuchando en el puerto", globals.KernelConfig.Port_ker)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /recibir_mensaje", utils_globales.RecibirMessage)
	mux.HandleFunc("POST /registrarIO", utils.RegistrarIO)
	mux.HandleFunc("POST /conectarCPU", utils.ConectarCPU)
	mux.HandleFunc("POST /syscalls", utils.Syscalls)

	err := http.ListenAndServe(":" + puerto_kernel, mux)
	
	if err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}	
