package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/memoria/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/memoria/utils"
)

func main() {
	utils_globales.ConfigurarLogger("../utils/loggers/memoria.log")

	globals.MemoriaConfig = utils_globales.InitConfiguracion[globals.Config]("./utils/config.json")

	globals.Memoria = make([]byte, globals.MemoriaConfig.Memory_size)
	globals.Frames =  make([]byte, globals.MemoriaConfig.Memory_size/globals.MemoriaConfig.Page_size)
	for i := 0; i < len(globals.Frames); i++ {
		globals.Frames[i] = 0 // Inicializa los frames a 0
	}

	log.Println("Memoria escuchando en el puerto:", globals.MemoriaConfig.Port_memory)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /recibir_mensaje", utils_globales.RecibirMessage)
	mux.HandleFunc("GET /verificar_espacio", utils.NotificarEspacio)
	mux.HandleFunc("GET /configuracion_paginacion", utils.GetConfiguracionPaginacion)
	//mux.HandleFunc("POST /escribir", utils.EscribirEnMemoria)
	mux.HandleFunc("GET /instruccion", utils.GetInstruccion)
	mux.HandleFunc("POST /cargar_pseudocodigo", utils.CargarPseudocodigo)

	puerto_memoria := ":" + strconv.Itoa(globals.MemoriaConfig.Port_memory)
	err := http.ListenAndServe(puerto_memoria, mux)
	
	if err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}
