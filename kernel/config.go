package main

import (
	"bufio"
	"log"
	"os"
	"strings"
)

func leerConfig(path string) map[string]string {
	config := make(map[string]string)
	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("No se pudo abrir el archivo de config: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		linea := scanner.Text()
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}

		partes := strings.SplitN(linea, "=", 2)
		if len(partes) == 2 {
			clave := strings.TrimSpace(partes[0])
			valor := strings.TrimSpace(partes[1])
			config[clave] = valor
		}
	}
	log.Println("Configuracion cargada correctamente.")
	return config
}

func validarConfig(config map[string]string, claves []string) {
	for _, clave := range claves {
		if _, ok := config[clave]; !ok {
			log.Fatalf("Falta la clave '%s' en el archivo de configuración", clave)
		}
	}
}