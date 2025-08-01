package utils

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/cpu/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

func EstaEnCache(pagina int) int {
	for _, entry := range globals.Cache.Entradas {
		if entry.Pagina == pagina && entry.Valido{
			return 1
		}
	}
	return 0
}

func LeerCache(dirLogicaSTR string, tamaño int) ([]byte, int, int) {
    time.Sleep(time.Duration(globals.CpuConfig.Cache_delay) * time.Millisecond)
    dirLogica, err := strconv.Atoi(dirLogicaSTR)

    offset := dirLogica % globals.Mmu.PageSize
    if err != nil {
        slog.Error(fmt.Sprintf("Error al convertir la dirección lógica a entero: %v", err))
        return nil, -1, -1
    }
	pagina := CalcularNroPaginas(dirLogica)
	for _, entry := range globals.Cache.Entradas {
		if entry.Pagina == pagina && entry.Valido {
            if len(entry.Contenido) < tamaño {
                return entry.Contenido, entry.DireccionFisica, pagina
            }
			return entry.Contenido[offset:offset+tamaño], entry.DireccionFisica, pagina
		}
	}
	return nil, -1, pagina // Return nil if no matching entry is found
}

func EscribirCache(dirLogicaSTR string, datos string) int {
    // time.Sleep(time.Duration(globals.CpuConfig.Cache_delay) * time.Millisecond)
    // dirLogica, err := strconv.Atoi(dirLogicaSTR)
    // if err != nil {
    //     slog.Error(fmt.Sprintf("Error al convertir la dirección lógica a entero: %v", err))
    //     return -1
    // }
    // pagina := CalcularNroPaginas(dirLogica)
    // for i, entry := range globals.Cache.Entradas {
    //     if entry.Pagina == pagina && entry.Valido {
    //         globals.Cache.Entradas[i].Contenido[] = []byte(datos)
    //         globals.Cache.Entradas[i].Modificado = true
    //         return globals.Cache.Entradas[i].DireccionFisica
    //     }
    // }
    // slog.Error(fmt.Sprintf("No se encontró la página %d en la caché para escribir", pagina))
    // return -1 // Return -1 if the page is not found in the cache
    time.Sleep(time.Duration(globals.CpuConfig.Cache_delay) * time.Millisecond)

	dirLogica, err := strconv.Atoi(dirLogicaSTR)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al convertir la dirección lógica a entero: %v", err))
		return -1
	}

	pagina := CalcularNroPaginas(dirLogica)
	offset := dirLogica % globals.Mmu.PageSize
	datosBytes := []byte(datos)

	for i, entry := range globals.Cache.Entradas {
		if entry.Pagina == pagina && entry.Valido {
			if offset+len(datosBytes) > len(entry.Contenido) {
				slog.Error(fmt.Sprintf("Escritura fuera de rango en caché. Offset: %d, Tamaño datos: %d, Largo página: %d", offset, len(datosBytes), len(entry.Contenido)))
				return -1
			}

			copy(globals.Cache.Entradas[i].Contenido[offset:], datosBytes)
			globals.Cache.Entradas[i].Modificado = true

			slog.Debug(fmt.Sprintf("Cache WRITE - Página: %d, Offset: %d, Valor: %s", pagina, offset, datos))
			return globals.Cache.Entradas[i].DireccionFisica
		}
	}

	slog.Error(fmt.Sprintf("No se encontró la página %d en la caché para escribir", pagina))
	return -1
}
   
func InsertarPaginaACache(dirLogicaSTR string, direccionFisica int, pid int) {
	// Paso 1: ¿Hay lugar libre?
    time.Sleep(time.Duration(globals.CpuConfig.Cache_delay) * time.Millisecond)
    dirLogica, err := strconv.Atoi(dirLogicaSTR)
    if err != nil {
        slog.Error(fmt.Sprintf("Error al convertir la dirección lógica a entero: %v", err))
        return
    }
    pagina := CalcularNroPaginas(dirLogica)

    if globals.CpuConfig.Cache_entries == 0 {
        slog.Debug("Cache en 0, saltando de InsertarPaginaACache")
        return
    }

    urlPage := fmt.Sprintf("http://%s:%d/leer?pid=%d&direccion=%d&tamaño=%d", 
			globals.CpuConfig.Ip_mem, globals.CpuConfig.Port_mem, 
			pid, direccionFisica, globals.Mmu.PageSize)

    respPage := utils_globales.EnviarGetRequest(urlPage)
    defer respPage.Body.Close()

    if respPage.StatusCode != http.StatusOK {
        slog.Error(fmt.Sprintf("Error al leer página de memoria desde InsertarPaginaACache: %s", respPage.Status))
        return
    }

    var respPageData globals.ReadResponse
    if err := json.NewDecoder(respPage.Body).Decode(&respPageData); err != nil {
        slog.Error("Error al decodificar página en InsertarPaginaACache", slog.String("error", err.Error()))
        return
    }
    contenido := []byte(respPageData.Datos)

	// for i := range globals.Cache.Entradas {
	// 	if !globals.Cache.Entradas[i].Valido {
	// 		globals.Cache.Entradas[i] = globals.EntradaCache{
    //             Pid: pid, // Asignar el PID correspondiente
	// 			Pagina:     pagina,
	// 			Contenido:  contenido,
    //             DireccionFisica: direccionFisica,
	// 			Usado:      true,
	// 			Modificado: false,
	// 			Valido:     true,
	// 		}
    //         slog.Info(fmt.Sprintf("PID: %d - Cache Add - Pagina: %d", pid, pagina))
	// 		return
	// 	}
	// }

    // Paso 2: Está llena → buscar víctima
    // Si no hay lugar, delegar al algoritmo configurado
    switch globals.CpuConfig.Cache_replace {
    case "CLOCK":
        reemplazoCLOCK(pagina, contenido, direccionFisica, pid) 
    case "CLOCK-M":
        reemplazoCLOCKM(pagina, contenido, direccionFisica, pid)
    default:
        slog.Error(fmt.Sprintf("Algoritmo de reemplazo desconocido: %s", globals.CpuConfig.Cache_replace))
    }
	
}

func reemplazoCLOCK(pagina int, contenido []byte, direccionFisica int, pid int) {
	for {
        // Avanzar el puntero de forma circular
        globals.Cache.Puntero = (globals.Cache.Puntero + 1) % len(globals.Cache.Entradas)
        
        // Si la entrada actual no ha sido usada, la reemplazamos
        if ((!globals.Cache.Entradas[globals.Cache.Puntero].Usado) || !globals.Cache.Entradas[globals.Cache.Puntero].Valido) {
            // Reemplazar la entrada
            if globals.Cache.Entradas[globals.Cache.Puntero].Modificado {
                ActualizarPaginasModificadas(globals.Cache.Entradas[globals.Cache.Puntero])
            }
            slog.Info(fmt.Sprintf("Pagina expulsada de caché: %d", globals.Cache.Entradas[globals.Cache.Puntero].Pagina))
            globals.Cache.Entradas[globals.Cache.Puntero] = globals.EntradaCache{
                Pid: pid, // Asignar el PID correspondiente
                Pagina:     pagina,
                Contenido:  contenido,
                DireccionFisica: direccionFisica,
                Usado:      true,
                Modificado: false,
                Valido:     true,
            }
            slog.Info(fmt.Sprintf("PID: %d - Cache Add - Pagina: %d", pid, pagina))
            return
        } else {
            // Si la entrada ha sido usada, quitamos el bit de uso y seguimos buscando
            globals.Cache.Entradas[globals.Cache.Puntero].Usado = false
        }
    }
}

func reemplazoCLOCKM(pagina int, contenido []byte, direccionFisica int, pid int) {
    // Primera vuelta: buscar (usado=0, modificado=0)
    for i := 0; i < len(globals.Cache.Entradas); i++ {
        globals.Cache.Puntero = (globals.Cache.Puntero + 1) % len(globals.Cache.Entradas)
        
        if (!globals.Cache.Entradas[globals.Cache.Puntero].Valido ||
            (!globals.Cache.Entradas[globals.Cache.Puntero].Usado && 
             !globals.Cache.Entradas[globals.Cache.Puntero].Modificado)) {
            // Encontramos candidato ideal: no usado y no modificado
            slog.Info(fmt.Sprintf("Pagina no usada y no modificada expulsada de caché: %d", globals.Cache.Entradas[globals.Cache.Puntero].Pagina))
            globals.Cache.Entradas[globals.Cache.Puntero] = globals.EntradaCache{
                Pid: pid, // Asignar el PID correspondiente
                Pagina:     pagina,
                Contenido:  contenido,
                DireccionFisica: direccionFisica,
                Usado:      true,
                Modificado: false,
                Valido:     true,
            }
            slog.Info(fmt.Sprintf("PID: %d - Cache Add - Pagina: %d", pid, pagina))
            return
        }
    }
    
    // Segunda vuelta: buscar (usado=0, modificado=1)
    for i := 0; i < len(globals.Cache.Entradas); i++ {
        globals.Cache.Puntero = (globals.Cache.Puntero + 1) % len(globals.Cache.Entradas)
        
        if !globals.Cache.Entradas[globals.Cache.Puntero].Usado && 
           globals.Cache.Entradas[globals.Cache.Puntero].Modificado {
            slog.Info(fmt.Sprintf("Pagina modificada expulsada de caché: %d", globals.Cache.Entradas[globals.Cache.Puntero].Pagina))
            
            // Reemplazar la entrada
            ActualizarPaginasModificadas(globals.Cache.Entradas[globals.Cache.Puntero])
            globals.Cache.Entradas[globals.Cache.Puntero] = globals.EntradaCache{
                Pid: pid, // Asignar el PID correspondiente
                Pagina:     pagina,
                Contenido:  contenido,
                DireccionFisica: direccionFisica,
                Usado:      true,
                Modificado: false,
                Valido:     true,
            }
            slog.Info(fmt.Sprintf("PID: %d - Cache Add - Pagina: %d", pid, pagina))
            return
        } else if globals.Cache.Entradas[globals.Cache.Puntero].Usado {
            // Reset del bit de uso para preparar una tercera vuelta si fuera necesaria
            globals.Cache.Entradas[globals.Cache.Puntero].Usado = false
        }
    }
    
    // Si llegamos aquí, no encontramos entradas no usadas
    // Volvemos a recorrer ahora que hemos reseteado los bits de uso
    reemplazoCLOCKM(pagina, contenido, direccionFisica, pid)
}

func ActualizarPaginasModificadas(entradaCache globals.EntradaCache) {
    // actualizar Memoria con las páginas modificadas de la caché
    if entradaCache.Modificado {
        url := fmt.Sprintf("http://%s:%d/escribir", globals.CpuConfig.Ip_mem, globals.CpuConfig.Port_mem)
        writeRequest := globals.WriteRequest{
            PID:      entradaCache.Pid, // Asignar el PID correspondiente
            Direccion: entradaCache.DireccionFisica,
            Datos:    string(entradaCache.Contenido),
        }
        body, err := json.Marshal(writeRequest)
        if err != nil {
            slog.Error(fmt.Sprintf("Error al codificar la solicitud de escritura: %v", err))
            return
        }
        response := utils_globales.EnviarPostRequest(url, body)
        if response.StatusCode != http.StatusOK {
            slog.Error(fmt.Sprintf("Error al escribir en memoria: %s", response.Status))
        } else {
            frame := entradaCache.DireccionFisica / globals.Mmu.PageSize
            slog.Info(fmt.Sprintf("PID: %d - Memory Update - Página: %d - Frame: %d", entradaCache.Pid, entradaCache.Pagina, frame))
        }
    }
}

func LimpiarCache() error{
    for i := range globals.Cache.Entradas {
        if globals.Cache.Entradas[i].Modificado {
            ActualizarPaginasModificadas(globals.Cache.Entradas[i])
        }
        globals.Cache.Entradas[i] = globals.EntradaCache{
            Pagina:     -1,
            Contenido:  nil,
            DireccionFisica: -1,
            Usado:      false,
            Modificado: false,
            Valido:     false,
        }
    }
    globals.Cache.Puntero = 0
    slog.Debug("Cache limpiada exitosamente")
    return nil
}

func HayCache() bool {
    return globals.CpuConfig.Cache_entries > 0
}