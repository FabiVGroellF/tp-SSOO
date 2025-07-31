package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"math"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/cpu/globals"
)

func Init_mmu_config() {
	// Construir la URL para obtener la configuración de paginación de la memoria
    url := fmt.Sprintf("http://%s:%d/configuracion_paginacion", globals.CpuConfig.Ip_mem, globals.CpuConfig.Port_mem)
    
    // Realizar la solicitud HTTP GET
    resp, err := http.Get(url)
    if err != nil {
        slog.Error(fmt.Sprintf("Error al enviar la solicitud POST: %v", err))
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        panic(fmt.Sprintf("Error al obtener configuración de paginación. Status: %d", resp.StatusCode))
    }
    
    // Decodificar la respuesta JSON
    var paginationConfig globals.PaginationConfig
    if err := json.NewDecoder(resp.Body).Decode(&paginationConfig); err != nil {
        panic(fmt.Sprintf("Error al decodificar la configuración de paginación: %v", err))
    }
    
    // Inicializar la MMU con la configuración obtenida
    globals.Mmu = &globals.MMU{
        PageSize:        paginationConfig.Page_size,
        EntriesPerTable: paginationConfig.Entries_per_page,
        Levels:          paginationConfig.Number_of_levels,
        TLBSize:         globals.CpuConfig.Tlb_entries,
        TLBAlgo:         globals.CpuConfig.Tlb_replace,
        TLB:             make([]globals.TLBEntry, globals.CpuConfig.Tlb_entries),
        OrdenActual:     0,
    }
	globals.Cache = &globals.CacheStruct{
		Entradas: make([]globals.EntradaCache, globals.CpuConfig.Cache_entries),
		Puntero: 0,
	}
	for i := range globals.Cache.Entradas {
		globals.Cache.Entradas[i].Contenido = make([]byte, paginationConfig.Page_size)
		globals.Cache.Entradas[i].Valido = false
	}
}
	

func ObtenerMarco(direccionLogica int, pid int) (int, int, int) {
	nroPagina := CalcularNroPaginas(direccionLogica)
	entradas, desplazamiento := CalcularEntradas(direccionLogica)

	if estaEnCache := EstaEnCache(nroPagina); estaEnCache == 1 {
		slog.Info(fmt.Sprintf("PID: %d - Cache HIT - Pagina: %d", pid, nroPagina))
		return 0, 0, estaEnCache
	}
	slog.Info(fmt.Sprintf("PID: %d - Cache MISS - Pagina: %d", pid, nroPagina))

	if marco, ok := BuscarTLB(nroPagina); ok {
		slog.Info(fmt.Sprintf("PID: %d - TLB HIT - Pagina: %d", pid, nroPagina))
		return marco, desplazamiento, 0
	}

	slog.Info(fmt.Sprintf("PID: %d - TLB MISS - Pagina: %d", pid, nroPagina))
	marco := consultarMarcoAMemoria(entradas, pid) // llamada al módulo Memoria

	AgregarTLB(nroPagina, marco)

	slog.Info(fmt.Sprintf("PID: %d - OBTENER MARCO - Página: %d - Marco: %d", pid, nroPagina, marco))
	return marco, desplazamiento, 0
}

func CalcularNroPaginas(direccionLogica int) int {
	nroPagina := direccionLogica / globals.Mmu.PageSize
	return nroPagina
}

func CalcularEntradas(direccionLogica int) ([]int, int) {
	nroPagina := direccionLogica / globals.Mmu.PageSize
	desplazamiento := direccionLogica % globals.Mmu.PageSize

	entradas := make([]int, globals.Mmu.Levels)
	for x := 1; x <= globals.Mmu.Levels; x++ {
		exp := globals.Mmu.Levels - x
		divisor := int(math.Pow(float64(globals.Mmu.EntriesPerTable), float64(exp)))
		entradas[x-1] = (nroPagina / divisor) % globals.Mmu.EntriesPerTable
	}
	return entradas, desplazamiento
}

func BuscarTLB(pagina int) (int, bool) {
	for i, entry := range globals.Mmu.TLB {
		if entry.Pagina == pagina && entry.Valido {
			if globals.Mmu.TLBAlgo == "LRU" {
				globals.Mmu.TLB[i].UltimoUso = time.Now().UnixNano()
			}

			return entry.Marco, true
		}
	}
	return 0, false
}

func AgregarTLB(pagina, marco int) {
	entry := globals.TLBEntry{
		Pagina:       pagina,
		Marco:        marco,
		UltimoUso:    time.Now().UnixNano(),
		OrdenLlegada: globals.Mmu.OrdenActual,
		Valido:       true,
	}
	globals.Mmu.OrdenActual++

	if globals.Mmu.TLBSize == 0 {
		slog.Debug(fmt.Sprintf("TLB deshabilitada, no se agrega entrada: %d", pagina))
		return
	}

	if len(globals.Mmu.TLB) < globals.Mmu.TLBSize {
		globals.Mmu.TLB = append(globals.Mmu.TLB, entry)
		return
	}

	// Reemplazo según algoritmo
	victima := 0
	if globals.Mmu.TLBAlgo == "FIFO" {
		min := globals.Mmu.TLB[0].OrdenLlegada
		for i, e := range globals.Mmu.TLB {
			if e.OrdenLlegada < min {
				min = e.OrdenLlegada
				victima = i
			}
		}
	} else if globals.Mmu.TLBAlgo == "LRU" {
		menosUsado := globals.Mmu.TLB[0].UltimoUso
		for i, e := range globals.Mmu.TLB {
			if e.UltimoUso < menosUsado {
				menosUsado = e.UltimoUso
				victima = i
			}
		}
	}
	slog.Info(fmt.Sprintf("Reemplazando de la TLB la pagina: %d con nueva pagina: %d", globals.Mmu.TLB[victima].Pagina, pagina))
	globals.Mmu.TLB[victima] = entry
}

func consultarMarcoAMemoria(entradas []int, pid int) int {
	url := fmt.Sprintf("http://%s:%d/obtener_marco", globals.CpuConfig.Ip_mem, globals.CpuConfig.Port_mem)

	reqBody := map[string]interface{}{
		"pid":      pid,
		"entradas": entradas,
	}

	jsonData, _ := json.Marshal(reqBody)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatalf("Error al consultar Memoria: %v", err)
	}
	defer resp.Body.Close()

	var response struct {
		Marco int `json:"marco"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		log.Fatalf("Error al decodificar respuesta de Memoria: %v", err)
	}

	return response.Marco
}

func LimpiarTLB() error {
	for i := range globals.Mmu.TLB {
		globals.Mmu.TLB[i] = globals.TLBEntry{
			Pagina:       0,
			Marco:        0,
			UltimoUso:    0,
			OrdenLlegada: 0,
			Valido:       false,
		}
	}
	globals.Mmu.OrdenActual = 0
	slog.Info("TLB limpiada exitosamente")
	return nil
}