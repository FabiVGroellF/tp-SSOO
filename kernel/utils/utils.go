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

	//"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/syscalls"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/kernel/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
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

func IniciarIO(ip string, puerto int, pid int, tiempo int) {
		// Se crea el paquete a enviar a la IO
		paquete := globals_structs.TrabajoIO{
			PID: pid,
			Tiempo: tiempo}
	
		body, err := json.Marshal(paquete)
		if err != nil {
			log.Fatalf("Error al codificar el paquete: %v", err)
		}
	
		// Se envía el paquete a la dirección IP y puerto especificados
		url := fmt.Sprintf("http://%s:%d/iniciarIO", ip, puerto)
		response, err := http.Post(url, "application/json", bytes.NewBuffer(body))
		
		if err != nil {
			log.Fatalf("Error al enviar el paquete: %v", err)
		}
	
		// Se logggea la respuesta recibida del kernel
		log.Printf("paquete enviado a %s:%d, status: %s", ip, puerto, response.Status)
}

func CrearPCB() int {
	// Crear un nuevo PCB
	globals.PID++
	pcb := globals.PCB{
		PID:    globals.PID,
		PC:     0,
		Estado: "NEW",
		ME:     map[string]int{"NEW": 1, "READY": 0, "EXEC": 0, "BLOCKED": 0, "EXIT": 0}, // TODO: Ver como incrementar las claves
		MT:     map[string]int{"NEW": 0, "READY": 0, "EXEC": 0, "BLOCKED": 0, "EXIT": 0},
	}
	globals.Procesos[pcb.PID] = pcb
	globals.ColaNew = append(globals.ColaNew, pcb.PID)
	// Notifico de forma indirecta que llego un nuevo proceso, metiendolo en la cola de NEW
	return pcb.PID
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
