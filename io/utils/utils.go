package utils

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/io/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

func RegistrarIO(ip string, puerto int, nombreIO string) { // La IO envia sus datos al kernel para que la registre
	url := fmt.Sprintf("http://%s:%d/registrarIO", ip, puerto) 
	body, err := json.Marshal(globals_structs.DatosIO{
		Nombre: nombreIO,
		Ip: globals.IoConfig.Ip_io,
		Puerto: globals.IoConfig.Port_io,
	})
	if err != nil {
		slog.Error(fmt.Sprintf("Error al codificar Datos de IO: %v", err))
	}
	r := utils_globales.EnviarPostRequest(url, body)
	defer r.Body.Close()
	slog.Debug(fmt.Sprintf("Datos de IO enviados a %s:%d, status: %s", ip, puerto, r.Status))
}

func IniciarIOEndpoint(w http.ResponseWriter, request *http.Request) {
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

	go IniciarIO(trabajoIO, nombre)
	w.WriteHeader(http.StatusOK)
}

func IniciarIO(trabajoIO globals_structs.TrabajoIO, nombre string){
	slog.Info(fmt.Sprintf("Inicio de IO: ## PID: %d - Inicio de IO - Tiempo: %d", trabajoIO.PID, trabajoIO.Tiempo)) 
	
	time.Sleep(trabajoIO.Tiempo) // El kernel ya envió el Tiempo en formato de milisegundos

	slog.Info(fmt.Sprintf("Finalización de IO: “## PID: %d - Fin de IO", trabajoIO.PID))

	// Se avisa al kernel que el trabajo de IO ha finalizado
	url := fmt.Sprintf("http://%s:%d/trabajo_io_finalizado", globals.IoConfig.Ip_ker, globals.IoConfig.Port_ker)
	body, err := json.Marshal(globals_structs.TrabajoIOFinalizado{
		PID: trabajoIO.PID,
		NombreIO: nombre,
	})
	if err != nil {
		slog.Error(fmt.Sprintf("Error al codificar el trabajo de IO finalizado: %v", err))
	}
	r := utils_globales.EnviarPostRequest(url, body)
	defer r.Body.Close()
}
