package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/memoria/globals"
	"github.com/sisoputnfrba/tp-golang/memoria/utils"
)

func main() {

	globals.ClientConfig = utils.InitConfiguracion("./utils/config.json")
	fmt.Println("Memoria escuchando en el puerto:", globals.ClientConfig.Port_memory)

	mux := http.NewServeMux()
	mux.HandleFunc("/recibir_mensaje", utils.RecibirMessage)

	puerto_memoria := ":" + strconv.Itoa(globals.ClientConfig.Port_memory)
	err := http.ListenAndServe(puerto_memoria, mux)
	
	if err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}
