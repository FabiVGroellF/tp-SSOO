package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/kernel/utils"
)

func main() {
	globals.ClientConfig = utils.InitConfiguracion("./utils/config.json")

	utils.EnviarMensaje(globals.ClientConfig.Ip_mem, globals.ClientConfig.Port_mem, "Hola Memoria, soy Kernel")

	puerto_kernel := strconv.Itoa(globals.ClientConfig.Port_ker)
	log.Println("Kernel escuchando en el puerto", globals.ClientConfig.Port_ker)

	mux := http.NewServeMux()
	mux.HandleFunc("/recibir_mensaje", utils.RecibirMessage)

	err := http.ListenAndServe(":" + puerto_kernel, mux)
	
	if err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}	
