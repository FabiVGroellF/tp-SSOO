package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"github.com/sisoputnfrba/tp-golang/utils/globals_structs"
)


func EnviarMensaje(ip string, puerto int, mensajeTXT string) {
	// Crear el mensaje a enviar
	mensaje := globals_structs.Mensaje{Mensaje: mensajeTXT}
	body, err := json.Marshal(mensaje)
	if err != nil {
		log.Fatalf("Error al codificar el mensaje: %v", err)
	}
	
	// Enviar el mensaje a la dirección IP y puerto especificados
	url := fmt.Sprintf("http://%s:%v/recibir_mensaje", ip, puerto)
	response, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Fatalf("Error al enviar el mensaje: %v", err)
	}
	defer response.Body.Close()

	// Leer la respuesta del servidor
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		log.Fatalf("Error al leer la respuesta: %v", err)
	}

	// Log de la respuesta
	log.Printf("Mensaje enviado a %s:%v, respuesta: %s status: %s", ip, puerto, responseBody, response.Status)
}