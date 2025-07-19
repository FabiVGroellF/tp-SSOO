package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strconv"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/cpu/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/cpu/handlers"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/cpu/utils"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

func main() {

	id := init_configuracion(os.Args)
	
	puerto_cpu := strconv.Itoa(globals.CpuConfig.Port_cpu)
	slog.Debug(fmt.Sprintf("CPU configurada con puerto: %d", globals.CpuConfig.Port_cpu))

	// Simula enviar una instrucción o mensaje
	utils_globales.EnviarMensaje(globals.CpuConfig.Ip_mem, globals.CpuConfig.Port_mem, "Hola Memoria, soy CPU")
	utils_globales.EnviarMensaje(globals.CpuConfig.Ip_ker, globals.CpuConfig.Port_ker, "Hola Kernel, soy CPU")

	go utils.RegistrarCPU(globals.CpuConfig.Ip_ker, globals.CpuConfig.Port_ker, id)

	mux := http.NewServeMux()
	mux.HandleFunc("/recibir_mensaje", utils_globales.RecibirMessage)
	mux.HandleFunc("POST /ciclo_instruccion", utils.CicloInstruccion)
	mux.HandleFunc("GET /desalojar", utils.DesalojarCPU)
	//mux.HandleFunc("POST /recibir_mensaje", utils_globales.RecibirMessage)

	err := http.ListenAndServe(":" + puerto_cpu, mux)
	if err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
	
}

// Funcion auxiliar para inicializar la configuracion de la CPU
func init_configuracion(args []string) int {
	if len(args) < 2{
		log.Println("Uso: ./cpu [identificador]")
		os.Exit(1) //
	}
	id, err := strconv.Atoi(args[1])
    if err != nil {
        log.Println("El identificador debe ser un número entero.")
        os.Exit(1)
    }
	globals.CpuConfig = utils_globales.InitConfiguracion[globals.Config]("./utils/config.json")
	
	utils_globales.ConfigurarLogger("../utils/loggers/cpu_" + strconv.Itoa(id) + ".log", globals.CpuConfig.Log_level)

	globals.Operaciones = map[string]globals.OperacionHandler{
		"NOOP":        handlers.NoopHandler{},
		"READ":        handlers.ReadHandler{},
		"WRITE":       handlers.WriteHandler{},
		"GOTO":        handlers.GotoHandler{},
		"IO":          handlers.IOHandler{},
		"INIT_PROC":   handlers.InitProcHandler{},
		"DUMP_MEMORY": handlers.DumpMemoryHandler{},
		"EXIT":        handlers.ExitHandler{},
	}

	utils.Init_mmu_config()

	globals.CpuId = &id // Guardar el ID de la CPU en la variable global

	return id
}
