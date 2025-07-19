package utils

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
)

func CicloInstruccion(w http.ResponseWriter, request *http.Request) {

	decoder := json.NewDecoder(request.Body)
	var req globals_structs.CicloInstruccionRequest
	err := decoder.Decode(&req)
	if err != nil {
		http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}

	// FETCH
	instr, err :=fetch(req.PC, req.PID)
	if err != nil {
		http.Error(w, "Error en fetch: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// DECODE
	handler, err := decode(&instr, req.PID)
	if err != nil {
		http.Error(w, "Error en decode: "+err.Error(), http.StatusBadRequest)
		return
	}

	// EXECUTE
	nuevoPC, err := execute(handler, instr, req.PID, req.PC)
	if err != nil {
		http.Error(w, "Error en execute: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// RESPUESTA
	resp := map[string]interface{}{
		"pid":      req.PID,
		"nuevo_pc": nuevoPC,
		"estado":   "OK",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)


}

func DesalojarCPU(w http.ResponseWriter, request *http.Request) {
	// Esta función se encarga de desalojar la CPU
	// Limpiar la cache
    if err := LimpiarCache(); err != nil {
        http.Error(w, "Error al limpiar cache: "+err.Error(), http.StatusInternalServerError)
        return
    }
    
    // Limpiar la TLB
    if err := LimpiarTLB(); err != nil {
        http.Error(w, "Error al limpiar TLB: "+err.Error(), http.StatusInternalServerError)
        return
    }
    slog.Info("## Llega interrupción al puerto Interrupt")
    // Respuesta exitosa
    respuesta := map[string]string{
        "estado": "OK",
        "mensaje": "CPU desalojada correctamente: cache y TLB limpiadas",
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(respuesta)
}