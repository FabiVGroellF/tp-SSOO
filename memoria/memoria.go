package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/memoria/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

func main() {
	utils_globales.ConfigurarLogger("../utils/loggers/memoria.log")

	globals.ClientConfig = utils_globales.InitConfiguracion[globals.Config]("./utils/config.json")

	log.Println("Memoria escuchando en el puerto:", globals.ClientConfig.Port_memory)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /recibir_mensaje", utils_globales.RecibirMessage)

	puerto_memoria := ":" + strconv.Itoa(globals.ClientConfig.Port_memory)
	err := http.ListenAndServe(puerto_memoria, mux)
	
	if err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}
