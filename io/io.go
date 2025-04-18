package main

import (
	"os"
	"log"
	"github.com/sisoputnfrba/tp-golang/io/globals"
	"github.com/sisoputnfrba/tp-golang/io/utils"
)


func main() {
	//ejecutar con "./io nombre "
	if len(os.Args) < 2 { //os.Args = 1 si NO se escribís "nombre", o sea SOLO "./io"
		log.Println("Uso: ./io [nombre]")
		os.Exit(1) //termina con un 1, porque hubo eRrOr
	}
	
	globals.ClientConfig = utils.InitConfiguracion("./utils/config.json")
	if globals.ClientConfig== nil {
		log.Fatalf("No se pudo cargar la configuración")
	}

	log.Println("Enviando Mensaje al kernel...")
	utils.EnviarMensaje(globals.ClientConfig.Ip_ker, globals.ClientConfig.Port_ker, "INSTRUCCION_CPU_1")
}
