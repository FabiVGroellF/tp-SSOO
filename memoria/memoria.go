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
	log.Println(globals.ClientConfig.Port_memory)
	mux.HandleFunc("/memoria/recive_message", utils.Recive_message)

	err := http.ListenAndServe(globals.ClientConfig.Port_memory, mux)

	if err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}
