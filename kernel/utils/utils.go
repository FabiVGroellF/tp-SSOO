package utils

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	//"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/syscalls"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

func CrearPCB(path string, tamanio  int) globals.PCB {
	// Crear un nuevo PCB
	globals.PID++
	pcb := globals.PCB{
		PID: globals.PID,
		PC: 0,
		ME: map[string]int{"NEW": 1, "READY": 0, "EXEC": 0, "BLOCKED": 0, "EXIT": 0},  // TODO: Ver como incrementar las claves
		MT: map[string]time.Duration{"NEW": 0, "READY": 0, "EXEC": 0, "BLOCKED": 0, "EXIT": 0},
		CODE: path,
		TAMANIO: tamanio,  
	}
	globals.Procesos[pcb.PID] = pcb
	globals.ColaNew = append(globals.ColaNew, pcb)
	// Notifico de forma indirecta que llego un nuevo proceso, metiendolo en la cola de NEW
	return pcb
}


func InicializarProceso(pcb globals.PCB) {
	// Inicializar la cola de NEW TODO: SEMAFOROS
	MemoriaLibre := preguntarMemoria(pcb)

	if MemoriaLibre {
		cambiarAReady(pcb)
		CargarCodigo(pcb)
	}
	
}


// TODO COMPLETAR FUNCION Y MEMORIA
func preguntarMemoria(pcb globals.PCB) bool{
	url := fmt.Sprintf("http://%s:%d/inicializar_proceso?tamanio_proceso=%d&pid=%d", globals.KernelConfig.Ip_mem, globals.KernelConfig.Port_mem, pcb.TAMANIO, pcb.PID)
	
	response:= utils_globales.EnviarGetRequest(url)
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		globals.CanalProcesoFinalizado <- true
		preguntarMemoria(pcb) 
	}
	return true 
}

func cambiarAReady(pcb globals.PCB) {
	// Cambiar el estado del proceso a READY
	pcb.ME["READY"] += 1

	// Agregar el proceso a la cola de READY
	globals.ColaReady = append(globals.ColaReady, pcb)
}

func cpuExiste(id int) bool {
    for _, cpu := range globals.CPUsActivas {
        if cpu.Id == id {
            return true
        }
    }
    return false
}


func CargarCodigo(pcb globals.PCB) {

	// CODIGO PARA CARGAR EL PSEUDOCODIGO DESDE UN ARCHIVO A MEMORIA
	instrucciones, err := parsearArchivoPseudocodigo(pcb.CODE)
    if err != nil {
		log.Printf("Error al parsear el archivo de pseudocódigo: %v", err)
		fmt.Println("error al leer el archivo")
		return 
    }
	payload := globals.PseudocodigoRequest{
        PID:           pcb.PID,
        Instrucciones: instrucciones,
    }

    jsonData, err := json.Marshal(payload)
    if err != nil {
		fmt.Println("error serializando JSON: %w", err)
        return 
    }
	url := fmt.Sprintf("http://%s:%v/cargar_pseudocodigo", globals.KernelConfig.Ip_mem, globals.KernelConfig.Port_mem)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
    if err != nil {
		fmt.Println("error haciendo POST a memoria: %w", err)
        return 
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusCreated {
		fmt.Printf("memoria devolvió código inesperado: %d", resp.StatusCode)
        return 
    }

    fmt.Println("Pseudocódigo enviado correctamente a Memoria")
}

func parsearArchivoPseudocodigo(filePath string) ([]globals_structs.Instrucciones, error) {
    var instrucciones []globals_structs.Instrucciones

    file, err := os.Open(filePath)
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


func CicloInstruccionCpu(pid int, pc int, datosCpu globals_structs.DatosCPU) {

	for {
		env := globals_structs.CicloInstruccionRequest{
			PID: pid,
			PC:  pc,
		}

		jsonData, err:= json.Marshal(env)
		if err != nil {
			fmt.Println("error serializando JSON: %w", err)
			return
		}
		
		url := fmt.Sprintf("http://%s:%v/ciclo_instruccion", datosCpu.Ip, datosCpu.Puerto)
		resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			fmt.Println("error haciendo POST a memoria: %w", err)
			return 
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			fmt.Printf("memoria devolvió código inesperado: %d", resp.StatusCode)
			return 
		}
		
		var respData map[string]interface{}
        if err := json.NewDecoder(resp.Body).Decode(&respData); err != nil {
            fmt.Printf("error decodificando respuesta: %v\n", err)
            return
        }
        
        // Update PC with the new value
        if nuevoPC, ok := respData["nuevo_pc"].(float64); ok {
            pc = int(nuevoPC)
            fmt.Printf("Ciclo de instrucción ejecutado correctamente, nuevo PC: %d\n", pc)
        } else {
            fmt.Println("Error: No se pudo obtener el nuevo PC de la respuesta")
            return
        }
	}
}

func desactivarIO(datosIo globals_structs.DatosIO) {
	// Eliminar el IO de la lista de IOs activas
	for i, io := range globals.IOsActivas {
		if io.Nombre == datosIo.Nombre {
			globals.IOsActivas = append(globals.IOsActivas[:i], globals.IOsActivas[i+1:]...)
			break
		}
	}
	for globals.ProcesosEsperandoIO[datosIo.Nombre] != nil {
		trabajo := globals.ProcesosEsperandoIO[datosIo.Nombre][0]
		globals.ProcesosEsperandoIO[datosIo.Nombre] = globals.ProcesosEsperandoIO[datosIo.Nombre][1:]
		cambiarProcesoAExit(trabajo.PID)
		log.Printf("Proceso %d cambiado a EXIT por desactivación de IO %s", trabajo.PID, datosIo.Nombre)
	}

	log.Printf("IO desactivada correctamente: %s", datosIo.Nombre)
}

func BuscarIo(nombre string) (globals_structs.DatosIO, bool) {
	for _, io := range globals.IOsActivas {
		if io.Nombre == nombre {
			return io, true
		}
	}
	return globals_structs.DatosIO{}, false
}

func cambiarProcesoAExit(pid int) {
	// Cambiar el estado del proceso a EXIT
	pcb := globals.Procesos[pid]
	pcb.ME["EXIT"] += 1
	globals.Procesos[pid] = pcb

	// Eliminar el proceso de la cola de READY
	for i, p := range globals.ColaBlocked {
		if p.PID == pid {
			globals.ColaBlocked = append(globals.ColaBlocked[:i], globals.ColaBlocked[i+1:]...)
			break
		}
	}

	log.Printf("Proceso %d cambiado a EXIT", pid)
}
