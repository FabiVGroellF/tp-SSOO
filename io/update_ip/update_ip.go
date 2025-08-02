package main

import (
    "encoding/json"
    "fmt"
    "net"
    "os"
    "path/filepath"
)

type IOConfig struct {
	Ip_io   string `json:"ip_io"`
	Port_io int `json:"port_io"`
	Ip_ker   string `json:"ip_kernel"`
	Port_ker int `json:"port_kernel"`
	Log_level string `json:"log_level"`
}

func updateFileIO(path string, newIP string) error {
    data, err := os.ReadFile(path)
    if err != nil {
        return fmt.Errorf("error leyendo %s: %v", path, err)
    }

    var cfg IOConfig
    if err := json.Unmarshal(data, &cfg); err != nil {
        return fmt.Errorf("error parseando %s: %v", path, err)
    }

    cfg.Ip_io = newIP

    updated, err := json.MarshalIndent(cfg, "", "    ")
    if err != nil {
        return fmt.Errorf("error serializando JSON para %s: %v", path, err)
    }

    if err := os.WriteFile(path, updated, 0644); err != nil {
        return fmt.Errorf("error escribiendo %s: %v", path, err)
    }

    fmt.Println("IP IO actualizada en:", path)
    return nil
}

func updateFileKERNEL(path string, newIP string) error {
    data, err := os.ReadFile(path)
    if err != nil {
        return fmt.Errorf("error leyendo %s: %v", path, err)
    }

    var cfg IOConfig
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
        fmt.Println("Uso: go run update_ip.go <io_ip> <kernel_ip>")
        os.Exit(1)
    }

    ioIP := os.Args[1]
    if net.ParseIP(ioIP) == nil {
        fmt.Println("IP inválida:", ioIP)
        os.Exit(1)
    }

	kernelIP := os.Args[2]
    if net.ParseIP(kernelIP) == nil {
        fmt.Println("IP inválida:", kernelIP)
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

    walkFnCPU := func(path string, d os.DirEntry, err error) error {
        if err != nil || d.IsDir() || filepath.Ext(path) != ".json" {
            return nil
        }
        return updateFileIO(path, ioIP)
    }

    err = filepath.WalkDir(utilsPath, walkFnCPU)
    if err != nil {
        fmt.Println("Error al recorrer archivos:", err)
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

    fmt.Println("IPs actualizadas correctamente en", utilsPath)
}