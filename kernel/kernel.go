package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/scheduler"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/utils"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

func main() {
	

	globals.KernelConfig = utils_globales.InitConfiguracion[globals.Config]("./utils/config.json")
	utils_globales.ConfigurarLogger("kernel.log", globals.KernelConfig.Log_level)
	IniciarPlanificadores(os.Args)

	utils_globales.EnviarMensaje(globals.KernelConfig.Ip_mem, globals.KernelConfig.Port_mem, "Hola Memoria, soy Kernel")
	//TODO Borrar esta linea cuando se implemente el handshake de memoria, este esta para probar la carga del pseudocodigo
	//utils.CargarCodigo(globals.KernelConfig.Ip_mem, globals.KernelConfig.Port_mem)

	puerto_kernel := strconv.Itoa(globals.KernelConfig.Port_ker)
	log.Println("Kernel escuchando en el puerto", globals.KernelConfig.Port_ker)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /recibir_mensaje", utils_globales.RecibirMessage)
	mux.HandleFunc("POST /registrarIO", utils.RegistrarIO)
	mux.HandleFunc("POST /conectarCPU", utils.ConectarCPU)
	mux.HandleFunc("POST /syscalls", utils.Syscalls)
	mux.HandleFunc("POST /finalizar_io", utils.FinalizarIO)
	mux.HandleFunc("POST /trabajo_io_finalizado", utils.TrabajoIOFinalizado)

	err := http.ListenAndServe(":" + puerto_kernel, mux)
	
	if err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}	


func IniciarPlanificadores(args []string) {
	// Agregar el nuevo proceso a la lista de procesos activos
	tamanio, err := strconv.Atoi(args[2])
	utils.CrearPCB(args[1], tamanio)
	if err != nil {
		log.Fatalf("Error al convertir el tamaño del proceso: %v", err)
	}
	if tamanio <= 0 {
		log.Fatalf("El tamaño del proceso debe ser un número entero positivo")
	}
	go scheduler.PlanificadorLargoPlazo()
	go scheduler.PlanificadorCortoPlazo()
	go scheduler.PlanificadorMedianoPlazo()
	
}