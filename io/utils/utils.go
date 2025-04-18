package utils

import (
	"encoding/json"
	"github.com/sisoputnfrba/tp-golang/io/globals"
	"log"
	"os"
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