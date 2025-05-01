package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-golang/io/globals"
	"github.com/sisoputnfrba/tp-golang/utils/globals_structs"
)

func IniciarIO(ip string, puerto int, nombreIO string) {
	// Crear el handshake inicial a enviar
	handshake := globals_structs.DatosIO{
		Nombre: nombreIO,
		Ip: globals.IoConfig.Ip_io,
		Puerto: globals.IoConfig.Port_io}
	body, err := json.Marshal(handshake)
	if err != nil {
		log.Fatalf("Error al codificar el handshake inicial: %v", err)
	}

	// Enviar el handshake inicial a la dirección IP y puerto especificados
	url := fmt.Sprintf("http://%s:%d/registrarIO", ip, puerto)
	response, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Fatalf("Error al enviar el handshake inicial: %v", err)
	}
	defer response.Body.Close()

	// Leer la respuesta del servidor
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		log.Fatalf("Error al leer la respuesta: %v", err)
	}

	log.Printf("## PID: %s - Inicio de IO - Tiempo: <TIEMPO_IO>", responseBody)

	time.Sleep(10 * time.Second) // Simulación de un retardo de 10 segundos 

	// Log de la respuesta
	log.Printf("Mensaje enviado a %s:%d, respuesta: %s status: %s", ip, puerto, responseBody, response.Status)
}

