package main

import (
    "encoding/json"
    "fmt"
    "net"
    "os"
    "path/filepath"
)

type KernelConfig struct {
	Ip_mem                  string  `json:"ip_memory"`
	Port_mem                int     `json:"port_memory"`
	Scheduler_algorithm     string  `json:"scheduler_algorithm"`
	Ready_ingress_algorithm string  `json:"ready_ingress_algorithm"`
	Alpha                   float32 `json:"alpha"`
	Initial_estimate        int     `json:"initial_estimate"`
	Suspension_time         int     `json:"suspension_time"`
	Log_level               string  `json:"log_level"`
	Port_ker                int     `json:"port_kernel"`
	Ip_ker                  string  `json:"ip_kernel"`
}

func updateFileMEMORIA(path string, newIP string) error {
    data, err := os.ReadFile(path)
    if err != nil {
        return fmt.Errorf("error leyendo %s: %v", path, err)
    }

    var cfg KernelConfig
    if err := json.Unmarshal(data, &cfg); err != nil {
        return fmt.Errorf("error parseando %s: %v", path, err)
    }

    cfg.Ip_mem = newIP

    updated, err := json.MarshalIndent(cfg, "", "    ")
    if err != nil {
        return fmt.Errorf("error serializando JSON para %s: %v", path, err)
    }

    if err := os.WriteFile(path, updated, 0644); err != nil {
        return fmt.Errorf("error escribiendo %s: %v", path, err)
    }

    fmt.Println("IP MEMORIA actualizada en:", path)
    return nil
}

func updateFileKERNEL(path string, newIP string) error {
    data, err := os.ReadFile(path)
    if err != nil {
        return fmt.Errorf("error leyendo %s: %v", path, err)
    }

    var cfg KernelConfig
    if err := json.Unmarshal(data, &cfg); err != nil {
        return fmt.Errorf("error parseando %s: %v", path, err)
    }

    cfg.Ip_ker = newIP

    updated, err := json.MarshalIndent(cfg, "", "    ")
    if err != nil {
        return fmt.Errorf("error serializando JSON para %s: %v", path, err)
    }

    if err := os.WriteFile(path, updated, 0644); err != nil {
        return fmt.Errorf("error escribiendo %s: %v", path, err)
    }

    fmt.Println("IP KERNEL actualizada en:", path)
    return nil
}

func main() {
    if len(os.Args) != 3 {
        fmt.Println("Uso: go run update_ip.go <kernel_ip> <memoria_ip>")
        os.Exit(1)
    }

	kernelIP := os.Args[1]
    if net.ParseIP(kernelIP) == nil {
        fmt.Println("IP inválida:", kernelIP)
        os.Exit(1)
    }

	memoriaIP := os.Args[2]
    if net.ParseIP(memoriaIP) == nil {
        fmt.Println("IP inválida:", memoriaIP)
        os.Exit(1)
    }

    // Obtener baseDir actual
    baseDir, err := os.Getwd()
    if err != nil {
        fmt.Println("Error al obtener el directorio:", err)
        os.Exit(1)
    }

    // Construir ruta relativa a kernel/utils (puedes cambiar "kernel" por "cpu", "memoria", etc.)
    utilsPath := filepath.Join(baseDir, "utils")

    if _, err := os.Stat(utilsPath); os.IsNotExist(err) {
        fmt.Println("Directorio no encontrado:", utilsPath)
        os.Exit(1)
    }

	walkFnKernel := func(path string, d os.DirEntry, err error) error {
        if err != nil || d.IsDir() || filepath.Ext(path) != ".json" {
            return nil
        }
        return updateFileKERNEL(path, kernelIP)
    }

    err = filepath.WalkDir(utilsPath, walkFnKernel)
    if err != nil {
        fmt.Println("Error al recorrer archivos:", err)
        os.Exit(1)
    }

	walkFnMemoria := func(path string, d os.DirEntry, err error) error {
        if err != nil || d.IsDir() || filepath.Ext(path) != ".json" {
            return nil
        }
        return updateFileMEMORIA(path, memoriaIP)
    }

    err = filepath.WalkDir(utilsPath, walkFnMemoria)
    if err != nil {
        fmt.Println("Error al recorrer archivos:", err)
        os.Exit(1)
    }

    fmt.Println("IPs actualizadas correctamente en", utilsPath)
}