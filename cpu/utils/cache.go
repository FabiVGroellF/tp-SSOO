package utils

import (
	"fmt"
	"log/slog"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/cpu/globals"
)

func EstaEnCache(pagina int) int {
	for _, entry := range globals.Cache.Entradas {
		if entry.Pagina == pagina && entry.Valido{
			return 1
		}
	}
	return 0
}

func LeerCache(dirLogica int, tamaño int) ([]byte, int) {
	pagina := CalcularNroPaginas(dirLogica)
	for _, entry := range globals.Cache.Entradas {
		if entry.Pagina == pagina && entry.Valido {
			return entry.Contenido[:tamaño], pagina
		}
	}
	return nil, pagina // Return nil if no matching entry is found
}

func InsertarPaginaACache(pagina int, contenido []byte, direccionFisica int) {
	// Paso 1: ¿Hay lugar libre?
	for i := range globals.Cache.Entradas {
		if !globals.Cache.Entradas[i].Valido {
			globals.Cache.Entradas[i] = globals.EntradaCache{
				Pagina:     pagina,
				Contenido:  contenido,
                DireccionFisica: direccionFisica,
				Usado:      true,
				Modificado: false,
				Valido:     true,
			}
			return
		}
	}

    // Paso 2: Está llena → buscar víctima
    // Si no hay lugar, delegar al algoritmo configurado
    switch globals.CpuConfig.Cache_replace {
    case "CLOCK":
        reemplazoCLOCK(pagina, contenido, direccionFisica) 
    case "CLOCK-M":
        reemplazoCLOCKM(pagina, contenido, direccionFisica)
    default:
        slog.Error(fmt.Sprintf("Algoritmo de reemplazo desconocido: %s", globals.CpuConfig.Cache_replace))
    }
	
}

func reemplazoCLOCK(pagina int, contenido []byte, direccionFisica int) {
	for {
        // Avanzar el puntero de forma circular
        globals.Cache.Puntero = (globals.Cache.Puntero + 1) % len(globals.Cache.Entradas)
        
        // Si la entrada actual no ha sido usada, la reemplazamos
        if !globals.Cache.Entradas[globals.Cache.Puntero].Usado {
            // Reemplazar la entrada
            // TODO actualizar si la página ha sido modificada
            globals.Cache.Entradas[globals.Cache.Puntero] = globals.EntradaCache{
                Pagina:     pagina,
                Contenido:  contenido,
                DireccionFisica: direccionFisica,
                Usado:      true,
                Modificado: false,
                Valido:     true,
            }
            return
        } else {
            // Si la entrada ha sido usada, quitamos el bit de uso y seguimos buscando
            globals.Cache.Entradas[globals.Cache.Puntero].Usado = false
        }
    }
}

func reemplazoCLOCKM(pagina int, contenido []byte, direccionFisica int) {
    // Primera vuelta: buscar (usado=0, modificado=0)
    for i := 0; i < len(globals.Cache.Entradas); i++ {
        globals.Cache.Puntero = (globals.Cache.Puntero + 1) % len(globals.Cache.Entradas)
        
        if !globals.Cache.Entradas[globals.Cache.Puntero].Usado && 
           !globals.Cache.Entradas[globals.Cache.Puntero].Modificado {
            // Encontramos candidato ideal: no usado y no modificado
            globals.Cache.Entradas[globals.Cache.Puntero] = globals.EntradaCache{
                Pagina:     pagina,
                Contenido:  contenido,
                DireccionFisica: direccionFisica,
                Usado:      true,
                Modificado: false,
                Valido:     true,
            }
            return
        }
    }
    
    // Segunda vuelta: buscar (usado=0, modificado=1)
    for i := 0; i < len(globals.Cache.Entradas); i++ {
        globals.Cache.Puntero = (globals.Cache.Puntero + 1) % len(globals.Cache.Entradas)
        
        if !globals.Cache.Entradas[globals.Cache.Puntero].Usado && 
           globals.Cache.Entradas[globals.Cache.Puntero].Modificado {
            //TODO Página modificada que debe escribirse en memoria
            slog.Info("Página modificada expulsada de caché", 
                "pagina", globals.Cache.Entradas[globals.Cache.Puntero].Pagina)
            
            // Reemplazar la entrada
            // TODO actualizar si la página ha sido modificada
            globals.Cache.Entradas[globals.Cache.Puntero] = globals.EntradaCache{
                Pagina:     pagina,
                Contenido:  contenido,
                DireccionFisica: direccionFisica,
                Usado:      true,
                Modificado: false,
                Valido:     true,
            }
            return
        } else if globals.Cache.Entradas[globals.Cache.Puntero].Usado {
            // Reset del bit de uso para preparar una tercera vuelta si fuera necesaria
            globals.Cache.Entradas[globals.Cache.Puntero].Usado = false
        }
    }
    
    // Si llegamos aquí, no encontramos entradas no usadas
    // Volvemos a recorrer ahora que hemos reseteado los bits de uso
    reemplazoCLOCKM(pagina, contenido, direccionFisica)
}