package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"

	//"time"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/endpoints"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/scheduler"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/syscalls"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/utils"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

func main() {
	// Inicializacion...
	configPath := "./utils/config.json" // Valor por defecto

    if len(os.Args) > 2 {
        configPath = os.Args[3]
    }
	
	globals.KernelConfig = utils_globales.InitConfiguracion[globals.Config](configPath)
	utils_globales.ConfigurarLogger("kernel.log", globals.KernelConfig.Log_level)
	puerto_kernel := strconv.Itoa(globals.KernelConfig.Port_ker)
	slog.Debug(fmt.Sprintf("Kernel escuchando en el puerto: %v", globals.KernelConfig.Port_ker))

	// Prueba de Conexion con Memoria
	utils_globales.EnviarMensaje(globals.KernelConfig.Ip_mem, globals.KernelConfig.Port_mem, "Hola Memoria, soy Kernel")
	
	// Inicio de Planificadores
	go IniciarPlanificadores(os.Args)

	// Configuracion de servidor HTTP para recibir notificaciones de IO y CPU
	mux := http.NewServeMux()
	mux.HandleFunc("POST /recibir_mensaje", utils_globales.RecibirMessage)
	mux.HandleFunc("POST /registrarIO", endpoints.RegistrarIO)
	mux.HandleFunc("POST /conectarCPU", endpoints.ConectarCPU)
	mux.HandleFunc("POST /syscalls", endpoints.Syscalls)
	mux.HandleFunc("POST /finalizar_io", endpoints.FinalizarIO)
	mux.HandleFunc("POST /trabajo_io_finalizado", endpoints.TrabajoIOFinalizado)

	slog.Info("Kernel escuchando en el puerto: " + puerto_kernel)
	err := http.ListenAndServe(":" + puerto_kernel, mux)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al iniciar el servidor: %v", err))
		os.Exit(1)
	}
}	

func IniciarPlanificadores(args []string) {
	// Agregar el nuevo proceso a la lista de procesos activos

	tamanio, err := strconv.Atoi(args[2])
	utils.CrearPCB(args[1], tamanio)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al convertir el tamaño del proceso: %v", err))
		os.Exit(1)
	}
	if tamanio < 0 {
		slog.Error("El tamaño del proceso debe ser mayor o igual a 0")
		os.Exit(1)
	}
	fmt.Println("Presione ENTER para iniciar los planificadores...")
    fmt.Scanln()
	
	// globals.CanalCpuFinalizada = make(chan bool, globals.ContadorCPU) // Canal para notificar que la CPU ha finalizado un proceso
	// for i := 0; i < globals.ContadorCPU; i++ {
	// 	globals.CanalCpuFinalizada <- true 
	// }
	//time.Sleep(15 * time.Second) // Espera para simular la carga del kernel
	go scheduler.PlanificadorLargoPlazo()
	go scheduler.PlanificadorCortoPlazo()
	go scheduler.PlanificadorMedianoPlazo()
	go syscalls.Exit_proceso_Bloqueado()
	
}