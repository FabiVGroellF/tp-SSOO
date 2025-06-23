package utils

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/memoria/globals"
	//"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
)


func CrearTablaDePaginas(tamaño_proceso int) int {
	// Crea una tabla de páginas con un tamaño dado, inicializada a -1
	fila := (tamaño_proceso + globals.MemoriaConfig.Page_size - 1) / globals.MemoriaConfig.Page_size

	//var tabla [fila][columna]int
	var tabla map[int]int
	for i := 0; i < fila; i++ {
		tabla[i] = 0 // Inicializa el número de página a -1
	}
	return len(tabla)
}

func NotificarEspacio(w http.ResponseWriter, request *http.Request) {
	// Verifica si hay espacio suficiente en memoria para un nuevo proceso

	if VerificarEspacio() {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hay espacio suficiente en memoria."))
	} else {
		w.WriteHeader(http.StatusInsufficientStorage)
		w.Write([]byte("No hay espacio suficiente en memoria."))
	}
}

func VerificarEspacio() bool {
	for i := 0; i < len(globals.Frames); i++ {
		if globals.Frames[i] == 0 {
			return true
		}
	}
	return false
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