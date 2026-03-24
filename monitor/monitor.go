package monitor

import (
	"fmt"
	"monitor-services/api"
	"net/http"
	"time"
)

func Check(url string) api.ServiceStatus {
    start := time.Now()

    resp, err := http.Get(url)
    if err != nil {
        return api.ServiceStatus{
            URL:       url,
            Error:     err.Error(),
            CheckedAt: time.Now(),
        }
    }
    defer resp.Body.Close()

    return api.ServiceStatus{
        URL:        url,
        StatusCode: resp.StatusCode,
        Duration:   time.Since(start),
        CheckedAt:  time.Now(),
    }
}

func StartMonitoring(urls []string, interval int, store *api.Store) {
    ticker := time.NewTicker(time.Duration(interval) * time.Second)
    defer ticker.Stop()

    fmt.Println("Monitoramento iniciado!")

    for {
        <-ticker.C
        fmt.Println("\n--- Checando URLs ---", time.Now().Format("15:04:05"))

        results := make(chan api.ServiceStatus, len(urls))

        for _, url := range urls {
            go func(u string) {
                results <- Check(u)
            }(url)
        }

        for range urls {
            r := <-results
            store.Update(r)
            if r.Error != "" {
                fmt.Printf("❌ %s | ERRO: %v\n", r.URL, r.Error)
            } else if r.StatusCode >= 400 {
                fmt.Printf("⚠️  %s | Status: %d | Tempo: %v\n", r.URL, r.StatusCode, r.Duration)
            } else {
                fmt.Printf("✅ %s | Status: %d | Tempo: %v\n", r.URL, r.StatusCode, r.Duration)
            }
        }
    }
}