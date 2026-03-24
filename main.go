package main

import (
	"fmt"
	"monitor-services/api"
	"monitor-services/config"
	"monitor-services/monitor"
)

func main() {
    fmt.Println("Monitor de Serviços iniciando...")

    cfg, err := config.Load("config.json")
    if err != nil {
        fmt.Println("Erro ao carregar config:", err)
        return
    }

    fmt.Println("Intervalo:", cfg.Interval, "segundos")
    fmt.Println("URLs monitoradas:")
    for _, url := range cfg.URLs {
        fmt.Println(" -", url)
    }

    store := api.NewStore()

    go monitor.StartMonitoring(cfg.URLs, cfg.Interval, store)

    fmt.Println("API rodando em http://localhost:8080")
    store.Start("8080")
}