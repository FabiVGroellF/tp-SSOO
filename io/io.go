package main

import (
	"os"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/io/globals"
	"github.com/sisoputnfrba/tp-golang/io/utils"
	"log"
)




func main() {
	//ejecutar con "./io nombre "
	if len(os.Args) < 2 { //os.Args = 1 si NO se escribís "nombre", o sea SOLO "./io"
		fmt.Println("Uso: ./io [nombre]")
		os.Exit(1) //termina con un 1, porque hubo eRrOr
	}

	globals.ClientConfig = utils.InitConfiguracion("./utils/config.json")
	if globals.ClientConfig== nil {
		log.Fatalf("No se pudo cargar la configuración")
	}

	log.Println("Enviando datos de contacto al Kernel...")
	utils.EnviarContactoInicial(globals.ClientConfig.Ip_ker, globals.ClientConfig.Port_ker, os.Args[1])

}
