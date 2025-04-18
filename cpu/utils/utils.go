package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-golang/cpu/globals"
	"github.com/sisoputnfrba/tp-golang/utils/archivo1"
)


func InitConfiguracion(filepath string) *globals.Config {
	// Inicializa la configuración del sistema
	var Configuracion *globals.Config
	
	configFile, err := os.Open(filepath)
	if err != nil {
		log.Fatalf("Error al abrir el archivo de configuración: %v", err)
	}
	defer configFile.Close()
	decoder := json.NewDecoder(configFile)
	decoder.Decode(&Configuracion)

	return Configuracion
}

func EnviarMensaje(ip string, puerto string, mensajeTXT string) {
	// Crear el mensaje a enviar
	mensaje := archivo1.Mensaje{Mensaje: mensajeTXT}
	body, err := json.Marshal(mensaje)
	if err != nil {
		log.Fatalf("Error al codificar el mensaje: %v", err)
	}
	
	// Enviar el mensaje a la dirección IP y puerto especificados
	url := fmt.Sprintf("http://%s:%s/memoria/recibir_mensaje", ip, puerto)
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
	log.Printf("Mensaje enviado a %s:%s, respuesta: %s status: %s", ip, puerto, responseBody, response.Status)
}