package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/cpu/globals"
)

func Init_mmu_config() {
	// Construir la URL para obtener la configuración de paginación de la memoria
    url := fmt.Sprintf("http://%s:%d/configuracion_paginacion", globals.CpuConfig.Ip_mem, globals.CpuConfig.Port_mem)
    
    // Realizar la solicitud HTTP GET
    resp, err := http.Get(url)
    if err != nil {
        log.Fatalf("Error al enviar la solicitud POST: %v", err)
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
    
    fmt.Printf("MMU inicializada con: Page Size: %d, Entries/Table: %d, Levels: %d, TLB Size: %d, TLB Algorithm: %s\n", 
        globals.Mmu.PageSize, 
        globals.Mmu.EntriesPerTable, 
        globals.Mmu.Levels, 
        globals.Mmu.TLBSize, 
        globals.Mmu.TLBAlgo)
}
	

