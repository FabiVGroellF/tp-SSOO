package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/io/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
)

// Función para inciar el dispositivo de IO enviando sus datos al kernel y quedando en espera a las peticiones del kernel
func RegistrarIO(ip string, puerto int, nombreIO string) {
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

	// Se logggea la respuesta recibida del kernel
	log.Printf("Handshake enviado a %s:%d, status: %s", ip, puerto, response.Status)
}

// Función para atender las peticiones del kernel
func IniciarIO(w http.ResponseWriter, request *http.Request) {
	// Leer el cuerpo de la solicitud
	decoder := json.NewDecoder(request.Body)
	var trabajoIO globals_structs.TrabajoIO
	err := decoder.Decode(&trabajoIO)

	if err != nil {
		http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}

	// Simulación de un retardo de tiempo segundos
	log.Printf("## PID: %d - Inicio de IO - Tiempo: %d", trabajoIO.PID, trabajoIO.Tiempo)
	time.Sleep(time.Duration(trabajoIO.Tiempo) * time.Second)
	log.Printf("## PID: %d - Fin de IO", trabajoIO.PID)

	w.WriteHeader(http.StatusOK)
}