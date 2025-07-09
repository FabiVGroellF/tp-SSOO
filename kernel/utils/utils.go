package utils

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"os"
	"strings"

	//"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/syscalls"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"

)

func RegistrarIO(w http.ResponseWriter, request *http.Request) {
	// Leer el cuerpo de la solicitud
	decoder := json.NewDecoder(request.Body)
	var datosIO globals_structs.DatosIO
	err := decoder.Decode(&datosIO)

	if err != nil {
		http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}

	log.Printf("Datos IO recibidos: Nombre: %s, IP: %s, Puerto: %d", datosIO.Nombre, datosIO.Ip, datosIO.Puerto)
	w.WriteHeader(http.StatusOK)

	// TODO: Agregar el IO a la lista de IOs activos
}




func CrearProceso(path string, tamanio int) {
	// Agregar el nuevo proceso a la lista de procesos activos
	pcb := CrearPCB(path, tamanio)

	globals.ProcesosActivos = append(globals.ProcesosActivos, pcb)

	newVacio(pcb)
	
	// TODO Loggear el nuevo proceso creado
	
}

func CrearPCB(path string, tamanio  int) globals.PCB {
	// Crear un nuevo PCB
	globals.PID++
	pcb := globals.PCB{
		PID: globals.PID,
		PC: 0,
		ME: map[string]int{"NEW": 1, "READY": 0, "EXEC": 0, "BLOCKED": 0, "EXIT": 0},  // TODO: Ver como incrementar las claves
		MT: map[string]float32{"NEW": 0, "READY": 0, "EXEC": 0, "BLOCKED": 0, "EXIT": 0},
		CODE: path,
		TAMANIO: tamanio,  
	}
	globals.Procesos[pcb.PID] = pcb
	globals.ColaNew = append(globals.ColaNew, pcb)
	// Notifico de forma indirecta que llego un nuevo proceso, metiendolo en la cola de NEW
	return pcb
}

func ColaNewVacio(pcb globals.PCB) {
	if globals.ColaNew == nil {
		inicializarProceso(pcb) // TODO
	} else {
		// Agregar el nuevo proceso a la cola de NEW
		revisarAlgoritmo(pcb) // TODO en
	}
}

func revisarAlgoritmo(pcb globals.PCB) {
	// Revisar el algoritmo de ingreso a la cola de NEW
	switch globals.KernelConfig.Scheduler_algorithm{
	case "FIFO":
		// FIFO: Se agrega al final de la cola
		globals.ColaNew = append(globals.ColaNew, pcb)
	case "PCP":
		// Proceso mas chico primero: Se ordena de menor a mayor por tamaño de Proceso
		globals.ColaNew = append(globals.ColaNew, pcb)
		sort.Slice(globals.ColaNew, func(i, j int) bool {
			return globals.ColaNew[i].TAMANIO < globals.ColaNew[j].TAMANIO
		})
	default:
		// TODO LOGGEAR ERROR
	}
}

func inicializarProceso(pcb globals.PCB) {
	// Inicializar la cola de NEW TODO: SEMAFOROS
	MemoriaLibre := preguntarMemoria(pcb)

	if MemoriaLibre {
		cambiarAReady(pcb)
	}
	
}


// TODO COMPLETAR FUNCION Y MEMORIA
func preguntarMemoria(pcb globals.PCB) bool{
	url := fmt.Sprintf("http://%s:%d/inicializar_proceso?tamanio_proceso=%d", globals.KernelConfig.Ip_mem, globals.KernelConfig.Port_mem, pcb.TAMANIO)
	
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

func esperarMemoria(pcb globals.PCB) {
}

func cpuExiste(id int) bool {
    for _, cpu := range globals.CPUsActivas {
        if cpu.Id == id {
            return true
        }
    }
    return false
}

func ConectarCPU(w http.ResponseWriter, request *http.Request){
	// Leer el cuerpo de la solicitud
	decoder := json.NewDecoder(request.Body)
	var datosCPU globals_structs.DatosCPU
	err := decoder.Decode(&datosCPU)
	
	if err != nil {
		http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}
	if cpuExiste(datosCPU.Id) {
		http.Error(w, "La CPU ya está registrada", http.StatusConflict)
		return
	}

	globals.CPUsActivas = append(globals.CPUsActivas, datosCPU)

	// ESTE CODIGO COMENTADO ES PARA PROBAR EL CICLO DE INSTRUCCION

	// env := globals_structs.CicloInstruccionRequest{
	// 	PID: 1, // TODO: Cambiar por el PID del proceso que se va a ejecutar
	// 	PC:  3, // TODO: Cambiar por el PC del proceso que se va a ejecutar
	// }

	// jsonData, err:= json.Marshal(env)
	
	// url := fmt.Sprintf("http://%s:%v/ciclo_instruccion", datosCPU.Ip, datosCPU.Puerto)
	// resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	// if err != nil {
	// 	fmt.Println("error haciendo POST a memoria: %w", err)
    //     return 
    // }
    // defer resp.Body.Close()

	log.Printf("Datos CPU recibidos: ID: %d, IP: %s, Puerto: %d", datosCPU.Id, datosCPU.Ip, datosCPU.Puerto)
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("CPU registrada correctamente"))
}

func CargarCodigo(ip string, puerto int) {

	// CODIGO PARA CARGAR EL PSEUDOCODIGO DESDE UN ARCHIVO A MEMORIA
	instrucciones, err := parsearArchivoPseudocodigo("./utils/test.txt")
    if err != nil {
		fmt.Println("error al leer el archivo")
		return 
    }
	payload := globals.PseudocodigoRequest{
        PID:           1,
        Instrucciones: instrucciones,
    }

    jsonData, err := json.Marshal(payload)
    if err != nil {
		fmt.Println("error serializando JSON: %w", err)
        return 
    }
	url := fmt.Sprintf("http://%s:%v/cargar_pseudocodigo", ip, puerto)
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

func Syscalls(w http.ResponseWriter, request *http.Request) {
	// Leer el cuerpo de la solicitud
	decoder := json.NewDecoder(request.Body)
	var syscallRequest globals_structs.SyscallRequest
	err := decoder.Decode(&syscallRequest)

	if err != nil {
		http.Error(w, "Error al leer el cuerpo de la solicitud", http.StatusBadRequest)
		return
	}

	log.Printf("Syscall recibida: PID: %d, Tipo: %s, Argumentos: %v", syscallRequest.PID, syscallRequest.NombreSyscall, syscallRequest.Argumentos)
}