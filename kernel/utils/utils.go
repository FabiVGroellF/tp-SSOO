package utils

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/syscalls"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
)

func IniciarIO(w http.ResponseWriter, request *http.Request){
	// Leer el cuerpo de la solicitud
	decoder := json.NewDecoder(request.Body)
	var datosIO globals_structs.DatosIO
	err := decoder.Decode(&datosIO)
	
	if err != nil {
		http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}
	

	log.Printf("Datos IO recibidos: Nombre: %s, IP: %s, Puerto: %d", datosIO.Nombre, datosIO.Ip, datosIO.Puerto)
	process := syscalls.INIT_PROC()
	jsonProcessID, err := json.Marshal(process.PID)
	if err != nil {
		http.Error(w, "Error al codificar el PID en JSON", http.StatusInternalServerError)
		return
	}
	// Enviar una respuesta al cliente
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(jsonProcessID))
}