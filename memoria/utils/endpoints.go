package utils

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/memoria/globals"
)

func InicializarProceso(w http.ResponseWriter, request *http.Request) {
	// Verifica si hay espacio suficiente en memoria para un nuevo proceso

	time.Sleep(time.Millisecond * time.Duration(globals.MemoriaConfig.Memory_delay)) // Simula el delay de memoria
	tamanio_procesoSTR := request.URL.Query().Get("tamanio_proceso")
	pid := request.URL.Query().Get("pid")
	tamanio_proceso, err := strconv.Atoi(tamanio_procesoSTR)
	if err != nil {
		http.Error(w, "Tamaño de proceso inválido", http.StatusBadRequest)
		return
	}

	globals.MutexMetricas.Lock()
	pidInt, err := strconv.Atoi(pid)
	if err != nil {
		http.Error(w, "PID inválido", http.StatusBadRequest)
		return
	}
	globals.MetricasPorProceso[pidInt] = globals.Metricas{
		AccesoATablas: 0,
		InstruccionesSolicitadas: 0,
		BajadasASwap: 0,
		SubidasAMemoria: 0,
		LecturasAMemoria: 0,
		EscriturasAMemoria: 0,
	}
    globals.MutexMetricas.Unlock()

	if VerificarEspacio(tamanio_proceso, pid) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hay espacio suficiente en memoria."))
	} else {
		w.WriteHeader(http.StatusInsufficientStorage)
		w.Write([]byte("No hay espacio suficiente en memoria."))
	}
}

func GetInstruccion(w http.ResponseWriter, r *http.Request) {
	// FUNCIÓN PARA OBTENER UNA INSTRUCCIÓN DE UN PROCESO DADO SU PID Y PC, ESTA SE ENVIA AL CPU CUANDO ES LLAMADO
    pidStr := r.URL.Query().Get("pid")
    pcStr := r.URL.Query().Get("pc")

    pid, _ := strconv.Atoi(pidStr)
    pc, _ := strconv.Atoi(pcStr)

	time.Sleep(time.Millisecond * time.Duration(globals.MemoriaConfig.Memory_delay)) // Simula el delay de memoria

	globals.MutexMetricas.Lock()
	metricas := globals.MetricasPorProceso[pid]
	metricas.InstruccionesSolicitadas++
	globals.MetricasPorProceso[pid] = metricas
	globals.MutexMetricas.Unlock()

	globals.MutexPseudocode.Lock()
    instrucciones, ok := globals.PseudocodeTable[pid]
	globals.MutexPseudocode.Unlock()

    if !ok {
        http.Error(w, "PID no encontrado", http.StatusNotFound)
        return
    }

    if pc < 0 || pc >= len(instrucciones) {
        http.Error(w, "PC fuera de rango", http.StatusBadRequest)
        return
    }

    instruccion := instrucciones[pc]
	slog.Info(fmt.Sprintf("## PID: %d - Obtener instrucción: %d - Instrucción: %s %s", pid, pc, instruccion.Operacion, instruccion.Argumentos))

    json.NewEncoder(w).Encode(instruccion)
}


func CargarPseudocodigo(w http.ResponseWriter, r *http.Request) {
	// FUNCIÓN PARA CARGAR EL PSEUDOCÓDIGO DE UN PROCESO EN MEMORIA
	var req globals.PseudocodigoRequest
    err := json.NewDecoder(r.Body).Decode(&req)
    if err != nil {
        http.Error(w, "JSON inválido", http.StatusBadRequest)
        return
    }
	
	instrucciones, nil := parsearArchivoPseudocodigo(req.NombreProceso)
	if nil != nil {
		http.Error(w, "Error al parsear el archivo de pseudocódigo", http.StatusInternalServerError)
		return
	}

    // Guardar instrucciones en la tabla
	globals.MutexPseudocode.Lock()
	globals.PseudocodeTable[req.PID] = instrucciones
	globals.MutexPseudocode.Unlock()

    w.WriteHeader(http.StatusCreated)
}

func GetConfiguracionPaginacion(w http.ResponseWriter, r *http.Request) {
	// FUNCIÓN PARA OBTENER LA CONFIGURACIÓN DE MEMORIA
	configuracion := globals.PaginationConfig{
		Page_size:    globals.MemoriaConfig.Page_size,
		Entries_per_page: globals.MemoriaConfig.Entries_per_page,
		Number_of_levels: globals.MemoriaConfig.Number_of_levels,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(configuracion)
}

func ObtenerMarco(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PID      int   `json:"pid"`
		Entradas []int `json:"entradas"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	time.Sleep(time.Millisecond * time.Duration(globals.MemoriaConfig.Memory_delay)) 
	marco := resolverMarco(req.PID, req.Entradas)

	globals.MutexMetricas.Lock()
	metricas := globals.MetricasPorProceso[req.PID]
	metricas.AccesoATablas += globals.MemoriaConfig.Number_of_levels
	globals.MetricasPorProceso[req.PID] = metricas
	globals.MutexMetricas.Unlock()


	slog.Debug(fmt.Sprintf("Marco obtenido: %d", marco))
	json.NewEncoder(w).Encode(map[string]int{
		"marco": marco,
	})
}

func EscribirEnMemoria(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PID      int    `json:"pid"`
		Direccion int   `json:"direccion"`
		Datos    string `json:"datos"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	tamaño := len(req.Datos)
	slog.Info(fmt.Sprintf("## PID: %d - Escritura - Dir. Física: %d - Tamaño: %d", req.PID, req.Direccion, tamaño))
	time.Sleep(time.Millisecond * time.Duration(globals.MemoriaConfig.Memory_delay))
	// convertir string a bytes
	datosBytes := []byte(req.Datos)
	copy(globals.Memoria[req.Direccion:], datosBytes)

	globals.MutexMetricas.Lock()
	metricas := globals.MetricasPorProceso[req.PID]
	metricas.EscriturasAMemoria++
	globals.MetricasPorProceso[req.PID] = metricas
	globals.MutexMetricas.Unlock()

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Datos escritos en memoria."))
}

func LeerDeMemoria(w http.ResponseWriter, r *http.Request) {
	pidStr := r.URL.Query().Get("pid")
	direccionStr := r.URL.Query().Get("direccion")
	tamañoStr := r.URL.Query().Get("tamaño")

	pid, _ := strconv.Atoi(pidStr)
	direccion, _ := strconv.Atoi(direccionStr)
	tamaño, _ := strconv.Atoi(tamañoStr)

	var response struct {
		PID      int    `json:"pid"`
		Direccion int   `json:"direccion"`
		Datos    string `json:"datos"`
	}
	slog.Info(fmt.Sprintf("## PID: %d - Lectura - Dir. Física: %d - Tamaño: %d", pid, direccion, tamaño))
	time.Sleep(time.Millisecond * time.Duration(globals.MemoriaConfig.Memory_delay))

	if pid < 0 || direccion < 0 || tamaño <= 0 {
		http.Error(w, "Parámetros inválidos", http.StatusBadRequest)
		return
	}
	datos := globals.Memoria[direccion:direccion+tamaño]
	
	response.PID = pid
	response.Direccion = direccion
	response.Datos = string(datos)

	globals.MutexMetricas.Lock()
	metricas := globals.MetricasPorProceso[pid]
	metricas.LecturasAMemoria++
	globals.MetricasPorProceso[pid] = metricas
	globals.MutexMetricas.Unlock()

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func FinalizarProceso(w http.ResponseWriter, r *http.Request) {
	// FUNCIÓN PARA FINALIZAR UN PROCESO
	pidStr := r.URL.Query().Get("pid")
	pid, err := strconv.Atoi(pidStr)

	time.Sleep(time.Millisecond * time.Duration(globals.MemoriaConfig.Memory_delay)) // Simula el delay de memoria

	if err != nil {
		http.Error(w, "PID inválido", http.StatusBadRequest)
		return
	}
	
	globals.MutexPseudocode.Lock()
	if _, exists := globals.PseudocodeTable[pid]; !exists {
		http.Error(w, "Proceso no encontrado", http.StatusNotFound)
		return
	}
	globals.MutexPseudocode.Unlock()

	marcos := ObtenerTodosLosMarcos(pid)
	globals.MutexFrames.Lock()
	for _, marco := range marcos {
		globals.Frames[marco] = 0 // Liberar el marco
	}
	globals.MutexFrames.Unlock()
	
	globals.MutexPseudocode.Lock()
	delete(globals.PseudocodeTable, pid)
	globals.MutexPseudocode.Unlock()

	globals.MutexTablasDePaginas.Lock()
	delete(globals.TablasDePaginasPorProceso, pid)
	globals.MutexTablasDePaginas.Unlock()


	globals.MutexMetricas.Lock()
	metricas := globals.MetricasPorProceso[pid]
	globals.MutexMetricas.Unlock()

	slog.Info(fmt.Sprintf("## PID: %d - Proceso Destruido - Métricas - Acc.T.Pag: %d; Inst.Sol.: %d; SWAP: %d; Mem.Prin.: %d; Lec.Mem.: %d; Esc.Mem.: %d", pid, 
	metricas.AccesoATablas, metricas.InstruccionesSolicitadas, 
	metricas.BajadasASwap, metricas.SubidasAMemoria, 
	metricas.LecturasAMemoria, metricas.EscriturasAMemoria))

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Proceso finalizado."))
}

func DumpMemory(w http.ResponseWriter, r *http.Request) {
	// FUNCIÓN PARA DUMP DE MEMORIA
	time.Sleep(time.Millisecond * time.Duration(globals.MemoriaConfig.Memory_delay)) // Simula el delay de memoria
	
	pidSTR := r.URL.Query().Get("pid")
	pid, err := strconv.Atoi(pidSTR)
	if err != nil {
		http.Error(w, "PID inválido", http.StatusBadRequest)
		return
	}
	slog.Info(fmt.Sprintf("## PID: %d - Memory Dump solicitado", pid))

	marcos := ObtenerTodosLosMarcos(pid)
	cantidadMarcos := len(marcos)
	if cantidadMarcos == 0 {
		http.Error(w, "No se encontraron marcos para el PID especificado", http.StatusNotFound)
		return
	}

	tamaño := cantidadMarcos * globals.MemoriaConfig.Page_size

	// Crear el archivo de dump con el formato <PID>-<TIMESTAMP>.dmp
    timestamp := time.Now().Format("20060102-150405") // formato YYYYMMDD-HHMMSS
    nombreArchivo := fmt.Sprintf("%s/%d-%s.dmp", globals.MemoriaConfig.Dump_path, pid, timestamp)

	archivo, err := os.OpenFile(nombreArchivo, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		http.Error(w, "Error al crear el archivo de dump", http.StatusInternalServerError)
		return
	}
	defer archivo.Close()
    
    archivo.WriteString(fmt.Sprintf("TAMAÑO: %d\n", tamaño))
    for i, marco := range marcos {
        inicio := marco * globals.MemoriaConfig.Page_size
        fin := inicio + globals.MemoriaConfig.Page_size
		if fin > len(globals.Memoria) {
			fin = len(globals.Memoria)
		}
		contenidoMarco := globals.Memoria[inicio:fin]
		archivo.WriteString(fmt.Sprintf("Marco %d: %s\n", i, string(contenidoMarco)))
    }


	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(http.StatusOK)
}

func MandarAswap(w http.ResponseWriter, r *http.Request) {
	// FUNCIÓN PARA MANDAR A SWAP

	time.Sleep(time.Millisecond * time.Duration(globals.MemoriaConfig.Memory_delay)) // Simula el delay de memoria
	pidStr := r.URL.Query().Get("pid")
	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		http.Error(w, "PID inválido", http.StatusBadRequest)
		return
	}

	marcos := ObtenerTodosLosMarcos(pid)
	if len(marcos) == 0 {
		slog.Warn(fmt.Sprintf("No se encontraron marcos para el PID: %d", pid))
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Proceso enviado a swap."))
		return
	}
	globals.MutexSwap.Lock()
	for _, marco := range marcos {
        inicio := marco * globals.MemoriaConfig.Page_size
        fin := inicio + globals.MemoriaConfig.Page_size
		if fin > len(globals.Memoria) {
			fin = len(globals.Memoria)
		}
		contenidoMarco := globals.Memoria[inicio:fin]
		globals.Swap = append(globals.Swap, contenidoMarco...)
		globals.ListaBloques = append(globals.ListaBloques, globals.BloqueStruct{FrameSwap: marco, PID: pid, SalioDeSwap: false})
		globals.MutexFrames.Lock()
		globals.Frames[marco] = 0
		globals.MutexFrames.Unlock()
    }
	globals.MutexSwap.Unlock()

	archivo, err := os.OpenFile(globals.MemoriaConfig.Swapfile_path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		http.Error(w, "Error al crear el archivo de swap", http.StatusInternalServerError)
		return
	}
	defer archivo.Close()
	archivo.Write(globals.Swap)

	globals.MutexTablasDePaginas.Lock()
	delete(globals.TablasDePaginasPorProceso, pid)
	globals.MutexTablasDePaginas.Unlock()

	globals.MutexMetricas.Lock()
	metricas := globals.MetricasPorProceso[pid]
	metricas.BajadasASwap++
	globals.MetricasPorProceso[pid] = metricas
	globals.MutexMetricas.Unlock()

	// Aquí se implementaría la lógica para enviar el proceso a swap
	// Por simplicidad, solo se simula un mensaje de éxito
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Proceso enviado a swap."))
}

func RecuperarDeSwap(w http.ResponseWriter, r *http.Request) {
	// FUNCIÓN PARA RECUPERAR UN PROCESO DE SWAP
	pidStr := r.URL.Query().Get("pid")
	pid, err := strconv.Atoi(pidStr)

	time.Sleep(time.Millisecond * time.Duration(globals.MemoriaConfig.Memory_delay)) // Simula el delay de memoria
	if err != nil {
		http.Error(w, "PID inválido", http.StatusBadRequest)
		return
	}

	tamañoStr := r.URL.Query().Get("tamaño")
	tamaño, err := strconv.Atoi(tamañoStr)
	if err != nil {
		http.Error(w, "Tamaño inválido", http.StatusBadRequest)
		return
	}
	
	var contenidoProceso []byte

	globals.MutexSwap.Lock()
	for i, bloque := range globals.ListaBloques {
		if bloque.PID == pid && !bloque.SalioDeSwap {
			contenidoProceso  = append(contenidoProceso, globals.Swap[i*globals.MemoriaConfig.Page_size:(i+1)*globals.MemoriaConfig.Page_size]...)
			globals.ListaBloques[i].SalioDeSwap = true
		}
	}
	globals.MutexSwap.Unlock()
	PasarAMemoria(pid, contenidoProceso, tamaño)
	slog.Info(fmt.Sprintf("## PID: %d - Proceso recuperado de swap", pid))

	globals.MutexMetricas.Lock()
	metricas := globals.MetricasPorProceso[pid]
	metricas.SubidasAMemoria++
	globals.MetricasPorProceso[pid] = metricas
	globals.MutexMetricas.Unlock()

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Proceso recuperado de swap."))
}

func HayEspacio(w http.ResponseWriter, r *http.Request) {
	// FUNCIÓN PARA VERIFICAR SI HAY ESPACIO EN MEMORIA
	tamanio_procesoSTR := r.URL.Query().Get("tamanio_proceso")
	pidSTR := r.URL.Query().Get("pid")

	tamanio, err := strconv.Atoi(tamanio_procesoSTR)
	if err != nil {
		http.Error(w, "Tamaño de proceso inválido", http.StatusBadRequest)
		return
	}
	pid, err := strconv.Atoi(pidSTR)
	if err != nil {
		http.Error(w, "PID inválido", http.StatusBadRequest)
		return
	}

	procesoInfo := ObtenerFramesNecesarios(tamanio, pid)
	frames_libres := ObtenerFramesLibres()

	if procesoInfo.FrameNecesarios <= frames_libres {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hay espacio suficiente en memoria para el proceso."))
	} else {
		http.Error(w, "No hay espacio suficiente en memoria", http.StatusInsufficientStorage)
	}
}