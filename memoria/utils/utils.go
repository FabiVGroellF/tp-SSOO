package utils

import (
	"bufio"
	"fmt"
	"log"
	"log/slog"
	"os"
	"strconv"
	"strings"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/memoria/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
	//"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
)

func CrearTablaDePaginas(tamaño_proceso int, pid int, procesoInfo *globals.ProcesoInfo) *globals.TablaDePagina {
    // Crea una tabla de páginas con un tamaño dado
    
    entradasPorTabla := globals.MemoriaConfig.Entries_per_page
    
    // Crear tabla de páginas multinivel
    tablaRaiz := crearTablaNivel(1, globals.MemoriaConfig.Number_of_levels, entradasPorTabla, procesoInfo)
    
    tablaDePagina := &globals.TablaDePagina{
        TablaRaiz: tablaRaiz,
    }
    
    globals.TablasDePaginasPorProceso[pid] = tablaDePagina
    return tablaDePagina
}

func crearTablaNivel(nivelActual, nivelesTotales, entradasPorTabla int, procesoInfo *globals.ProcesoInfo) *globals.TablaNivel {
    tabla := &globals.TablaNivel{
        Entradas: make([]globals.EntradaTabla, entradasPorTabla),
    }
    
    slog.Debug(fmt.Sprintf("Creando tabla de nivel %d con %d entradas", nivelActual, entradasPorTabla))
    for i := range tabla.Entradas {
        if procesoInfo.FrameNecesarios > 0 {
            if nivelActual == nivelesTotales {
                // Último nivel → asignar marco físico real
                tabla.Entradas[i] = globals.EntradaTabla{
                    EsUltimoNivel: true,
                    Marco:         asignarMarcoLibre(procesoInfo),
                }
            } else {
                // Nivel intermedio → crear siguiente nivel
                tabla.Entradas[i] = globals.EntradaTabla{
                    EsUltimoNivel: false,
                    Siguiente: crearTablaNivel(nivelActual+1, nivelesTotales, entradasPorTabla, procesoInfo),
                }
            }
        } else {
            // No quedan marcos disponibles, marcar como no asignado
            tabla.Entradas[i] = globals.EntradaTabla{
                EsUltimoNivel: true,
                Marco:         -1, // Indica que no hay marco asignado
            }
        }
    }
    
    return tabla
}

// Función para asignar un marco libre
func asignarMarcoLibre(procesoInfo *globals.ProcesoInfo) int {
    globals.MutexFrames.Lock()
    defer globals.MutexFrames.Unlock()
    for i, ocupado := range globals.Frames {
        if ocupado == 0 {
            globals.Frames[i] = 1 // Marcar como ocupado
            procesoInfo.FrameNecesarios-- // Reducir el número de marcos necesarios
            return i
        }
    }
    return -1 // No hay marcos libres
}


func VerificarEspacio(tamanio int, pidSTR string) bool {
    pid, err := strconv.Atoi(pidSTR)
    if err != nil {
        return false
    }
	procesoInfo := ObtenerFramesNecesarios(tamanio, pid)
	frames_libres := ObtenerFramesLibres()

	if procesoInfo.FrameNecesarios <= frames_libres {
        globals.MutexTablasDePaginas.Lock()
		CrearTablaDePaginas(tamanio, pid, procesoInfo)
        globals.MutexTablasDePaginas.Unlock()
        slog.Info(fmt.Sprintf("## PID: %d - Proceso Creado - Tamaño: %d", pid, tamanio))
		return true
	}
	return false
}

func ObtenerFramesNecesarios(tamanio int, pid int) *globals.ProcesoInfo {
    frames_necesarios := (tamanio + globals.MemoriaConfig.Page_size - 1) / globals.MemoriaConfig.Page_size
    globals.InfoProcesos[pid] = &globals.ProcesoInfo{
        PID: pid,
        FrameNecesarios: frames_necesarios,
    }
    return globals.InfoProcesos[pid]
}

func ObtenerFramesLibres() int {
    globals.MutexFrames.Lock()
    defer globals.MutexFrames.Unlock()
	frames_libres := 0
	for _, frame := range globals.Frames {
		if frame == 0 {
			frames_libres++
		}
	}
	return frames_libres
}


func resolverMarco(pid int, entradas []int) int {
    globals.MutexTablasDePaginas.Lock()
    defer globals.MutexTablasDePaginas.Unlock()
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

func parsearArchivoPseudocodigo(name string) ([]globals_structs.Instrucciones, error) {
    var instrucciones []globals_structs.Instrucciones

    filepath := globals.MemoriaConfig.Script_path + name

    file, err := os.Open(filepath)
    if err != nil {
        return nil, fmt.Errorf("no se pudo abrir el archivo: %w", err)
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        linea := strings.TrimSpace(scanner.Text())
        if linea == "" {
            continue // ignorar líneas vacías
        }

        partes := strings.Fields(linea)
        instruccion := globals_structs.Instrucciones{
            Operacion:  partes[0],
            Argumentos: partes[1:],
        }
        instrucciones = append(instrucciones, instruccion)
    }

    if err := scanner.Err(); err != nil {
        return nil, fmt.Errorf("error leyendo el archivo: %w", err)
    }

    return instrucciones, nil
}

func ObtenerTodosLosMarcos(pid int) []int {
    globals.MutexTablasDePaginas.Lock()
    defer globals.MutexTablasDePaginas.Unlock()
    tabla, ok := globals.TablasDePaginasPorProceso[pid]
    if !ok {
        log.Fatalf("Tabla de páginas no encontrada para PID %d", pid)
    }

    var marcos []int

    ObtenerMarcoDeTabla(*tabla.TablaRaiz, &marcos)
    return marcos
}

func ObtenerMarcoDeTabla(tabla globals.TablaNivel, marcos *[]int) {

    for _, entrada := range tabla.Entradas {
        if entrada.EsUltimoNivel {
            if entrada.Marco != -1 { // Si hay un marco asignado
                *marcos = append(*marcos, entrada.Marco)
            }
        } else {
            ObtenerMarcoDeTabla(*entrada.Siguiente, marcos)
        }
    }
}

func PasarAMemoria(pid int, contenido []byte, tamaño int) {
    VerificarEspacio(tamaño , strconv.Itoa(pid))

    globals.MutexTablasDePaginas.Lock()
    tabla := globals.TablasDePaginasPorProceso[pid]
    globals.MutexTablasDePaginas.Unlock()

    if tabla == nil {
        log.Fatalf("Tabla de páginas no encontrada para PID %d", pid)
    }
    // Asignar marcos a las páginas del proceso
    marcos := ObtenerTodosLosMarcos(pid)
    // Cargar contenido en los marcos en Memoria
    for i, marco := range marcos {
        inicio := marco * globals.MemoriaConfig.Page_size
        fin := inicio + globals.MemoriaConfig.Page_size
        if i*globals.MemoriaConfig.Page_size < len(contenido) {
            // if fin > len(contenido) {
            //     fin = len(contenido)
            // }
            copy(globals.Memoria[inicio:fin], contenido[i*globals.MemoriaConfig.Page_size:(i+1)*globals.MemoriaConfig.Page_size])
        } else {
            break // No hay más contenido para cargar
        }
    }
}
