# 🔍 Monitor de Serviços HTTP

Um monitor leve de serviços HTTP desenvolvido em Go. Verifica periodicamente a disponibilidade de URLs usando **goroutines** para requisições paralelas e expõe uma **API REST** para consultar o status dos serviços em tempo real.

---

## 🚀 Funcionalidades

- Monitoramento paralelo de múltiplas URLs via goroutines
- Detecção de falhas (erros de conexão e status HTTP >= 400)
- Medição do tempo de resposta de cada serviço
- API REST para consulta de status em tempo real
- Configuração simples via arquivo JSON

---

## 📁 Estrutura do Projeto

```
monitor-servicos/
├── main.go           # Ponto de entrada da aplicação
├── config.json       # URLs e configurações do monitor
├── config/
│   └── config.go     # Leitura do arquivo de configuração
├── monitor/
│   └── monitor.go    # Lógica de monitoramento com goroutines
└── api/
    └── api.go        # API REST com os endpoints de status
```

---

## ⚙️ Configuração

Edite o arquivo `config.json` na raiz do projeto:

```json
{
    "interval": 30,
    "urls": [
        "https://google.com",
        "https://github.com",
        "https://httpstat.us/500"
    ]
}
```

| Campo | Descrição |
|---|---|
| `interval` | Intervalo em segundos entre cada verificação |
| `urls` | Lista de URLs a serem monitoradas |

---

## 🛠️ Como rodar

### Pré-requisitos

- [Go 1.21+](https://go.dev/dl/)

### Instalação

```bash
git clone https://github.com/seu-usuario/monitor-servicos.git
cd monitor-servicos
```

### Executando

```bash
go run main.go
```

Ou compilando primeiro:

```bash
go build -o monitor.exe .
.\monitor.exe
```

---

## 🌐 API REST

Com a aplicação rodando, acesse:

### `GET /status`
Retorna o status atual de todas as URLs monitoradas.

```json
[
    {
        "url": "https://google.com",
        "status_code": 200,
        "duration_ms": 312000000,
        "checked_at": "2026-03-24T14:32:10Z"
    },
    {
        "url": "https://httpstat.us/500",
        "status_code": 500,
        "duration_ms": 201000000,
        "checked_at": "2026-03-24T14:32:10Z"
    }
]
```

### `GET /health`
Verifica se a API está no ar.

```json
{ "status": "ok" }
```

---

## 📊 Saída no terminal

```
Monitor de Serviços iniciando...
Intervalo: 30 segundos
URLs monitoradas:
 - https://google.com
 - https://github.com
 - https://httpstat.us/500

Monitoramento iniciado!
API rodando em http://localhost:8080

--- Checando URLs --- 14:32:10
✅ https://google.com | Status: 200 | Tempo: 312ms
✅ https://github.com | Status: 200 | Tempo: 287ms
⚠️  https://httpstat.us/500 | Status: 500 | Tempo: 201ms
```

| Ícone | Significado |
|---|---|
| ✅ | Serviço online (status < 400) |
| ⚠️ | Serviço com erro (status >= 400) |
| ❌ | Serviço inacessível (falha de conexão) |

---

## 🧠 Tecnologias

- **Go** — linguagem principal
- **goroutines** — requisições paralelas
- **channels** — comunicação entre goroutines
- **net/http** — requisições HTTP e servidor da API
- **sync.RWMutex** — proteção de dados concorrentes
- **encoding/json** — leitura de config e resposta da API

---

## 📄 Licença

MIT
