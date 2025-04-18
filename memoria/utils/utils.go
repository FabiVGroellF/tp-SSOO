package utils

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-golang/memoria/globals"
)

type Mensaje struct {
	Mensaje string `json:"mensaje"`
}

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

func Recive_message(w http.ResponseWriter, request *http.Request) {
	// Aquí se recibiría el mensaje del kernel
	// Por ejemplo, podrías leer el cuerpo de la solicitud y procesarlo
	decoder := json.NewDecoder(request.Body)
	log.Println("Recibiendo mensaje")
	log.Println(request.Body)
	var mensaje Mensaje
	err := decoder.Decode(&mensaje)
	if err != nil {
		log.Printf("Error al decodificar el mensaje: %v", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar el mensaje"))
		return
	}

	log.Printf("Mensaje recibido: %s", mensaje)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Mensaje recibido"))
}