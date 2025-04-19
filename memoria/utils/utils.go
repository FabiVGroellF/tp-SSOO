package utils

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-golang/memoria/globals"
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

func RecibirMessage(w http.ResponseWriter, request *http.Request) {
	decoder := json.NewDecoder(request.Body)
	log.Println("Recibiendo mensaje")
	var mensaje archivo1.Mensaje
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