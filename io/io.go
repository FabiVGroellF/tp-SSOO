package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/io/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/io/utils"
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
	utils_globales.ConfigurarLogger("io.log")

	// Se carga el archivo de configuración
	globals.IoConfig = utils_globales.InitConfiguracion[globals.Config]("./utils/config.json")
	log.Println("IO", ioName, "configurado en puerto:", globals.IoConfig.Port_io)

	// Se registra el dispositivo de IO en el kernel haciendo un handshake inicial|
	utils.RegistrarIO(globals.IoConfig.Ip_ker, globals.IoConfig.Port_ker, ioName)

	// Crear un canal sin buffer para comunicarse con el Kernel
    canalIniciarIO := make(chan globals.TrabajoIO, 0)

    // Manejar las señales SIGINT y SIGTERM utilizando Signal Notify
    sigs := make(chan os.Signal, 1)
    signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

    // Bucle infinito para leer peticiones del Kernel y manejar la finalización del modulo de IO
	log.Println("IO", ioName, "esperando peticiones del Kernel...")
    for {
        select {
        case trabajoIO := <-canalIniciarIO:
            // Hacer el trabajo de IO
            utils.IniciarIO(trabajoIO, ioName)

        case s := <-sigs:
            // Maneja la finalización del modulo de IO
            log.Printf("Se recibió la señal %v\n", s)

			// TODO Notificar al kernel que el dispositivo de IO se esta cerrando
            return
        }
    }
}
