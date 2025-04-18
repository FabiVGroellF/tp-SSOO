package main

import (
	"bufio"
	"fmt"
	"log"
	"net"

	"github.com/sisoputnfrba/tp-golang/cpu/globals"
	"github.com/sisoputnfrba/tp-golang/cpu/utils"
)

func main() {
	// Dirección del kernel (hardcodeada o leída de config)

	globals.ClientConfig = utils.InitConfiguracion("./utils/config.json")

	utils.EnviarMensaje(globals.ClientConfig.Ip_mem, globals.ClientConfig.Port_mem, "INSTRUCCION_CPU_1")

	conn, err := net.Dial("tcp", globals.ClientConfig.Ip_ker)
	if err != nil {
		log.Fatalf("CPU no se pudo conectar al kernel: %v", err)
	}
	defer conn.Close()

	log.Println("CPU conectada al kernel.")

	// Simula enviar una instrucción o mensaje
	mensaje := "INSTRUCCION_CPU_1"
	fmt.Fprintf(conn, "%s\n", mensaje)

	// Recibe respuesta
	respuesta, _ := bufio.NewReader(conn).ReadString('\n')
	log.Printf("Respuesta del kernel: %s", respuesta)
}
