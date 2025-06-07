package utils

import (
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/memoria/globals"
	"net/http"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/memoria"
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

	if globals.MemoriaLibre {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hay espacio suficiente en memoria."))
	} else {
		w.WriteHeader(http.StatusInsufficientStorage)
		w.Write([]byte("No hay espacio suficiente en memoria."))
	}
}

func VerificarEspacio(lista []byte) bool {
	for i := 0; i < len(lista); i++ {
		if lista[i] == 0 {
			return true
		}
	}
	return false
}