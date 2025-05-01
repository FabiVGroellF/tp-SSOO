package utils_globales

import (
	"encoding/json"
	"log"
	"os"
)


func InitConfiguracion[Config any](filepath string) *Config {
	// Inicializa la configuración del sistema
	var Configuracion *Config

	configFile, err := os.Open(filepath)
	if err != nil {
		log.Fatalf("Error al abrir el archivo de configuración: %v", err)
	}

	defer configFile.Close()
	decoder := json.NewDecoder(configFile)
	decoder.Decode(&Configuracion)

	return Configuracion
}