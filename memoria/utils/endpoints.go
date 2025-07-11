package utils

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/memoria/globals"
)

func InicializarProceso(w http.ResponseWriter, request *http.Request) {
	// Verifica si hay espacio suficiente en memoria para un nuevo proceso
	tamanio_procesoSTR := request.URL.Query().Get("tamanio_proceso")
	pid := request.URL.Query().Get("pid")
	tamanio_proceso, err := strconv.Atoi(tamanio_procesoSTR)
	if err != nil {
		http.Error(w, "Tamaño de proceso inválido", http.StatusBadRequest)
		return
	}


	if VerificarEspacio(tamanio_proceso, pid) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hay espacio suficiente en memoria."))
	} else {
		w.WriteHeader(http.StatusInsufficientStorage)
		w.Write([]byte("No hay espacio suficiente en memoria."))
	}
}

func GetInstruccion(w http.ResponseWriter, r *http.Request) {
	// FUNCIÓN PARA OBTENER UNA INSTRUCCIÓN DE UN PROCESO DADO SU PID Y PC, ESTA SE ENVIA AL CPU CUANDO ES LLAMADO
    pidStr := r.URL.Query().Get("pid")
    pcStr := r.URL.Query().Get("pc")

    pid, _ := strconv.Atoi(pidStr)
    pc, _ := strconv.Atoi(pcStr)

    instructions, ok := globals.PseudocodeTable[pid]
    if !ok {
        http.Error(w, "PID no encontrado", http.StatusNotFound)
        return
    }

    if pc < 0 || pc >= len(instructions) {
        http.Error(w, "PC fuera de rango", http.StatusBadRequest)
        return
    }

    instruction := instructions[pc]

    json.NewEncoder(w).Encode(instruction)
}


func CargarPseudocodigo(w http.ResponseWriter, r *http.Request) {
	// FUNCIÓN PARA CARGAR EL PSEUDOCÓDIGO DE UN PROCESO EN MEMORIA
	var req globals.PseudocodigoRequest
    err := json.NewDecoder(r.Body).Decode(&req)
    if err != nil {
        http.Error(w, "JSON inválido", http.StatusBadRequest)
        return
    }

    // Guardar instrucciones en la tabla
	globals.PseudocodeTable[req.PID] = req.Instrucciones

    w.WriteHeader(http.StatusCreated)
}

func GetConfiguracionPaginacion(w http.ResponseWriter, r *http.Request) {
	// FUNCIÓN PARA OBTENER LA CONFIGURACIÓN DE MEMORIA
	configuracion := globals.PaginationConfig{
		Page_size:    globals.MemoriaConfig.Page_size,
		Entries_per_page: globals.MemoriaConfig.Entries_per_page,
		Number_of_levels: globals.MemoriaConfig.Number_of_levels,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(configuracion)
}

func ObtenerMarco(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PID      int   `json:"pid"`
		Entradas []int `json:"entradas"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	marco := resolverMarco(req.PID, req.Entradas)
	print("Marco obtenido: ", marco, "\n")
	json.NewEncoder(w).Encode(map[string]int{
		"marco": marco,
	})
}