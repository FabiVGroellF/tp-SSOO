package utils

import (
	"log"
	"strconv"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/memoria/globals"
	//"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
)

func CrearTablaDePaginas(tamaño_proceso int, pidSTR string) *globals.TablaDePagina {
    // Crea una tabla de páginas con un tamaño dado
    pid, err := strconv.Atoi(pidSTR)
    if err != nil {
        return nil
    }
    entradasPorTabla := globals.MemoriaConfig.Entries_per_page
    
    // Crear tabla de páginas multinivel
    tablaRaiz := crearTablaNivel(1, globals.MemoriaConfig.Number_of_levels, entradasPorTabla)
    
    tablaDePagina := &globals.TablaDePagina{
        TablaRaiz: tablaRaiz,
    }
    
    globals.TablasDePaginasPorProceso[pid] = tablaDePagina
    return tablaDePagina
}

func crearTablaNivel(nivelActual, nivelesTotales, entradasPorTabla int) *globals.TablaNivel {
    tabla := &globals.TablaNivel{
        Entradas: make([]globals.EntradaTabla, entradasPorTabla),
    }
    
    log.Printf("Creando tabla de nivel %d con %d entradas", nivelActual, entradasPorTabla)
    for i := range tabla.Entradas {
        if nivelActual == nivelesTotales {
            // Último nivel → asignar marco físico real
            tabla.Entradas[i] = globals.EntradaTabla{
                EsUltimoNivel: true,
                Marco:         asignarMarcoLibre(),// FIXME: Asignar solo marcos necesarios
            }
        } else {
            // Nivel intermedio → crear siguiente nivel
            tabla.Entradas[i] = globals.EntradaTabla{
                EsUltimoNivel: false,
                Siguiente: crearTablaNivel(nivelActual+1, nivelesTotales, entradasPorTabla),
            }
        }
    }
    
    return tabla
}

// Función para asignar un marco libre
func asignarMarcoLibre() int {
    for i, ocupado := range globals.Frames {
        if ocupado == 0 {
            globals.Frames[i] = 1 // Marcar como ocupado
            return i
        }
    }
    return -1 // No hay marcos libres
}


func VerificarEspacio(tamanio int, pid string) bool {
	frames_necesarios := (tamanio + globals.MemoriaConfig.Page_size - 1) / globals.MemoriaConfig.Page_size
	frames_libres := ObtenerFramesLibres()

	if frames_necesarios <= frames_libres {
		CrearTablaDePaginas(tamanio, pid)
		return true
	}
	return false
}

func ObtenerFramesLibres() int {
	frames_libres := 0
	for _, frame := range globals.Frames {
		if frame == 0 {
			frames_libres++
		}
	}
	return frames_libres
}


func resolverMarco(pid int, entradas []int) int {
	proceso, ok := globals.TablasDePaginasPorProceso[pid]
	if !ok {
		log.Fatalf("PID %d no encontrado", pid)
	}

	nivel := proceso.TablaRaiz
	for i, entrada := range entradas {
		if entrada >= len(nivel.Entradas) {
			log.Fatalf("Entrada %d fuera de rango en nivel %d", entrada, i)
		}

		ent := nivel.Entradas[entrada]
		if ent.EsUltimoNivel {
			return ent.Marco
		} else {
			nivel = ent.Siguiente
		}
	}

	log.Fatal("No se llegó a un marco válido")
	return -1
}