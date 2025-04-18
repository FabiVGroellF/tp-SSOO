package main

import (
	"net/http"
	"github.com/sisoputnfrba/tp-golang/memoria/globals"
	"github.com/sisoputnfrba/tp-golang/memoria/utils"
	"log"
)

func main() {

	globals.ClientConfig = utils.InitConfiguracion("./utils/config.json")

	mux := http.NewServeMux()
	mux.HandleFunc("/memoria/recibir_mensaje", utils.RecibirMessage)

	err := http.ListenAndServe(globals.ClientConfig.Port_memory, mux)
	
	if err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}
