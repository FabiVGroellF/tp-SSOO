package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"bytes"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/cpu/globals"
)

type Mensaje struct {
	Mensaje string `json:"mensaje"`
}

func InitConfiguracion(filepath string) *globals.Config {
	// Inicializa la configuración del sistema
	// Aquí se pueden cargar configuraciones desde un archivo o establecer valores por defecto
	// Por ejemplo, podrías usar un paquete como "encoding/json" para leer un archivo JSON de configuración
	var Configuracion *globals.Config
	// En este caso, simplemente inicializamos la configuración con valores por defecto
	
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
	// Aquí se implementaría la lógica para enviar un mensaje a otro proceso
	// Podrías usar un socket TCP o UDP, dependiendo
	mensaje := Mensaje{Mensaje: mensajeTXT}
	body, err := json.Marshal(mensaje)
	if err != nil {
		log.Fatalf("Error al codificar el mensaje: %v", err)
	}
	log.Printf("http://%s:%s/memoria/recive_message", ip, puerto)
	url := fmt.Sprintf("http://%s:%s/memoria/recive_message", ip, puerto)
	response, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Fatalf("Error al enviar el mensaje: %v", err)
	}

	log.Printf("Mensaje enviado a %s:%s, respuesta: %s", ip, puerto, response.Status)
}