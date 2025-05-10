package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	// "time"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/io/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
)

// Función para inciar el dispositivo de IO enviando sus datos al kernel y quedando en espera a las peticiones del kernel
func IniciarIO(ip string, puerto int, nombreIO string) {
	// Se crea el handshake a enviar al kernel
	handshake := globals_structs.DatosIO{
		Nombre: nombreIO,
		Ip: globals.IoConfig.Ip_io,
		Puerto: globals.IoConfig.Port_io}

	body, err := json.Marshal(handshake)
	if err != nil {
		log.Fatalf("Error al codificar el handshake inicial: %v", err)
	}

	// Se envía el handshake inicial a la dirección IP y puerto especificados
	url := fmt.Sprintf("http://%s:%d/registrarIO", ip, puerto)
	response, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Fatalf("Error al enviar el handshake inicial: %v", err)
	}
	defer response.Body.Close()

	// Se lee la respuesta del kernel
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		log.Fatalf("Error al leer la respuesta: %v", err)
	} 

	// Se logggea la respuesta recibida del kernel
	log.Printf("Mensaje enviado a %s:%d, respuesta: %s status: %s", ip, puerto, responseBody, response.Status)
}

// Función para atender las peticiones del kernel
// Se loguea el inicio del dispositivo de IO
// log.Printf("## PID: %s - Inicio de IO - Tiempo: <TIEMPO_IO>", responseBody)
// time.Sleep(10 * time.Second) // Simulación de un retardo de 10 segundos
// log.Printf("## PID: <PID> - Fin de IO", responseBody)