package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strconv"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/memoria/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/memoria/utils"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

func main() {
	configPath := "./utils/config.json" // Valor por defecto

    if len(os.Args) > 1 {
        configPath = os.Args[1]
    }

	globals.MemoriaConfig = utils_globales.InitConfiguracion[globals.Config](configPath)
	utils_globales.ConfigurarLogger("memoria.log", globals.MemoriaConfig.Log_level)
	limpiarSwap()

	globals.Memoria = make([]byte, globals.MemoriaConfig.Memory_size)
	globals.Frames =  make([]byte, globals.MemoriaConfig.Memory_size/globals.MemoriaConfig.Page_size)

	slog.Debug(fmt.Sprintf("Memoria escuchando en el puerto: %d", globals.MemoriaConfig.Port_memory))

	mux := http.NewServeMux()
	mux.HandleFunc("POST /recibir_mensaje", utils_globales.RecibirMessage)
	mux.HandleFunc("GET /inicializar_proceso", utils.InicializarProceso)
	mux.HandleFunc("GET /hay_espacio", utils.HayEspacio)
	mux.HandleFunc("GET /configuracion_paginacion", utils.GetConfiguracionPaginacion)
	mux.HandleFunc("POST /obtener_marco", utils.ObtenerMarco)
	mux.HandleFunc("POST /escribir", utils.EscribirEnMemoria)
	mux.HandleFunc("GET /leer", utils.LeerDeMemoria)
	mux.HandleFunc("GET /instruccion", utils.GetInstruccion)
	mux.HandleFunc("POST /cargar_pseudocodigo", utils.CargarPseudocodigo)
	mux.HandleFunc("GET /finalizar_proceso", utils.FinalizarProceso)
	mux.HandleFunc("GET /dump_memory", utils.DumpMemory)
	mux.HandleFunc("GET /mandar_a_swap", utils.MandarAswap)
	mux.HandleFunc("GET /recuperar_de_swap", utils.RecuperarDeSwap)

	puerto_memoria := ":" + strconv.Itoa(globals.MemoriaConfig.Port_memory)
	slog.Info("Memoria escuchando en el puerto: " + puerto_memoria)
	err := http.ListenAndServe(puerto_memoria, mux)
	
	if err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}

func limpiarSwap() {
	err := os.Truncate(globals.MemoriaConfig.Swapfile_path, 0)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al limpiar el archivo de swap: %v", err))
		os.Exit(1)
	}
	slog.Debug("Archivo de swap limpiado correctamente")
}