package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/io/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

// Función para inciar el dispositivo de IO enviando sus datos al kernel y quedando en espera a las peticiones del kernel
func RegistrarIO(ip string, puerto int, nombreIO string) {
	// Se crea el handshake a enviar al kernel
	handshake := globals_structs.DatosIO{
		Nombre: nombreIO,
		Ip: globals.IoConfig.Ip_io,
		Puerto: globals.IoConfig.Port_io,
	}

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

func IniciarIOEndpoint(w http.ResponseWriter, request *http.Request) {
	// Leer el cuerpo de la solicitud
	decoder := json.NewDecoder(request.Body)
	var trabajoIO globals_structs.TrabajoIO
	err := decoder.Decode(&trabajoIO)

	if err != nil {
		http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}

	nombre := request.URL.Query().Get("nombre")
	if nombre == "" {
		http.Error(w, "El nombre del IO no puede estar vacío", http.StatusBadRequest)
		return
	}

	log.Printf("Inicio de IO: ## PID: %d - Inicio de IO - Tiempo: %d", trabajoIO.PID, trabajoIO.Tiempo) 
	go IniciarIO(trabajoIO, nombre)

	w.WriteHeader(http.StatusOK)
}

func IniciarIO(trabajoIO globals_structs.TrabajoIO, nombre string){
	log.Printf("Inicio de IO: ## PID: %d - Inicio de IO - Tiempo: %d", trabajoIO.PID, trabajoIO.Tiempo) 
	time.Sleep(trabajoIO.Tiempo) // Simula el retardo del IO
	log.Printf("Finalización de IO: “## PID: %d - Fin de IO", trabajoIO.PID)
	url := fmt.Sprintf("http://%s:%d/trabajo_io_finalizado", globals.IoConfig.Ip_ker, globals.IoConfig.Port_ker)
	body, err := json.Marshal(globals_structs.TrabajoIOFinalizado{
		PID: trabajoIO.PID,
		NombreIO: nombre,
	})
	if err != nil {
		log.Fatalf("Error al codificar el trabajo de IO finalizado: %v", err)
	}
	r := utils_globales.EnviarPostRequest(url, body)
	defer r.Body.Close()
}
