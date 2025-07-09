package utils

import (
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



func VerificarEspacio() bool {
	for i := 0; i < len(globals.Frames); i++ {
		if globals.Frames[i] == 0 {
			return true
		}
	}
	return false
}

