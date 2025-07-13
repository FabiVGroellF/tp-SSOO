package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/io/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/io/utils"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

func main() {
	// Revisa que se haya agregado el nombre del dispositivo de IO al iniciar el programa
	if len(os.Args) < 2 {
		log.Println("Uso: ./io [nombre]")
		os.Exit(1) //
	}
	ioName := os.Args[1]

	// Se configura el logger
	

	// Se carga el archivo de configuración
	globals.IoConfig = utils_globales.InitConfiguracion[globals.Config]("./utils/config.json")
	utils_globales.ConfigurarLogger("io.log", globals.IoConfig.Log_level)
	log.Println("IO", ioName, "configurado en puerto:", globals.IoConfig.Port_io)

	// Se registra el dispositivo de IO en el kernel haciendo un handshake inicial|
	utils.RegistrarIO(globals.IoConfig.Ip_ker, globals.IoConfig.Port_ker, ioName)
	// Manejar las señales SIGINT y SIGTERM utilizando Signal Notify
    go signalHandler(ioName)

	puerto_io := strconv.Itoa(globals.IoConfig.Port_io)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /iniciar_io", utils.IniciarIOEndpoint)

	err := http.ListenAndServe(":" + puerto_io, mux)
	
	if err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
            
}

func signalHandler(ioName string) {
	// Manejar las señales SIGINT y SIGTERM utilizando Signal Notify
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	for {
		s := <-sigs
		// Maneja la finalización del modulo de IO
		log.Printf("Se recibió la señal %v, en la io: %s\n", s, ioName)
		url := fmt.Sprintf("http://%s:%d/finalizar_io", globals.IoConfig.Ip_ker, globals.IoConfig.Port_ker)
		body, err := json.Marshal(globals_structs.IODesconectada{
			Nombre: ioName,
		})
		if err != nil {
			log.Fatalf("Error al codificar la desconexión del IO: %v", err)
		}
		r := utils_globales.EnviarPostRequest(url, body)
		defer r.Body.Close()
		return
	}
}
