# Picotador 🎬

Sistema automatizado para monitorar canais do YouTube, baixar vídeos, cortá-los em Shorts de 15 segundos e fazer upload automático.

## 📋 Funcionalidades

- **Monitoramento automático**: Busca vídeos novos nos canais configurados a cada hora
- **Deduplicação**: Verifica se o vídeo já existe no banco antes de inserir
- **Download**: Baixa vídeos usando yt-dlp
- **Corte**: Corta vídeos em segmentos de 15 segundos usando ffmpeg (formato vertical para Shorts)
- **Upload**: Faz upload dos Shorts para o YouTube em playlists dedicadas
- **Controle HTTP**: API REST para controlar processos, ver logs e estatísticas
- **Logs estruturados**: Logging em console, arquivo e banco de dados com nível verboso opcional

## 🏗️ Arquitetura

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   Fetcher       │     │   Processor     │     │   Control       │
│   (Processo 1)  │     │   (Processo 2)  │     │   (Processo 3)  │
├─────────────────┤     ├─────────────────┤     ├─────────────────┤
│ • Busca canais  │     │ • Baixa vídeos  │     │ • HTTP API      │
│ • Lista vídeos  │     │ • Corta em 15s  │     │ • Start/Stop    │
│ • Salva no DB   │     │ • Upload YT     │     │ • Logs/Stats    │
│ • A cada 1h     │     │ • A cada 1h     │     │ • Verbose toggle│
└────────┬────────┘     └────────┬────────┘     └────────┬────────┘
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 ▼
                    ┌────────────────────────┐
                    │    MySQL               │
                    │  • channels            │
                    │  • videos              │
                    │  • shorts              │
                    │  • logs                │
                    │  • process_control     │
                    └────────────────────────┘
```

## 🚀 Início Rápido

### Pré-requisitos

- Go 1.23+
- MySQL 8.0+
- yt-dlp
- ffmpeg
- youtube-upload (opcional, para upload real)

### Instalação

```bash
# Clone o repositório
git clone https://github.com/residentivo/picotador.git
cd picotador

# Execute o setup
chmod +x scripts/setup.sh
./scripts/setup.sh

# Edite a configuração
vim configs/config.yaml

# Execute
go run cmd/picotador/main.go
```

### Configuração

Copie `configs/config.yaml.example` para `configs/config.yaml` e preencha:

```yaml
database:
  host: "localhost"
  port: 3306
  user: "picotador"
  password: "sua_senha"
  name: "picotador"
  sslmode: "false"
  client_id: "seu_client_id"
  client_secret: "seu_client_secret"
  redirect_url: "http://localhost:8080/auth/callback"

youtube:
  api_key: "sua_api_key"
  channel_ids: "UCxxxxxx,UCyyyyyy"  # IDs dos canais separados por vírgula
  playlist_prefix: "cortes "

control:
  port: 8080
  verbose_logging: false
```

## 📡 API de Controle

### Status dos processos
```bash
GET /api/v1/status
```

### Parar fetcher
```bash
POST /api/v1/fetcher/stop
{"mode": "immediate"}  # ou "drain"
```

### Iniciar fetcher
```bash
POST /api/v1/fetcher/start
{"interval_hours": 1}
```

### Parar processor
```bash
POST /api/v1/processor/stop
{"mode": "immediate"}
```

### Iniciar processor
```bash
POST /api/v1/processor/start
{"interval_hours": 1}
```

### Ver logs
```bash
GET /api/v1/logs?level=info&limit=100&offset=0
```

### Toggle verbose logging
```bash
POST /api/v1/logs/verbose
{"enabled": true}
```

### Estatísticas
```bash
GET /api/v1/stats
```

## 🐳 Docker

```dockerfile
# Build
docker build -t picotador .

# Run
docker run -d \
  --name picotador \
  -p 8080:8080 \
  -v $(pwd)/configs:/app/configs \
  -v $(pwd)/downloads:/app/downloads \
  -v $(pwd)/shorts:/app/shorts \
  -v $(pwd)/logs:/app/logs \
  picotador
```

Para usar com MySQL (recomendado):

```bash
# Iniciar com Docker Compose (inclui MySQL)
docker-compose up -d

# Ver logs
docker-compose logs -f
```

## 📁 Estrutura do Projeto

```
picotador/
├── cmd/picotador/          # Entry point
├── configs/                # Configurações (não versionar config.yaml)
├── internal/
│   ├── config/             # Carregamento de config
│   ├── database/           # MySQL + schema
│   ├── logger/             # Logging estruturado
│   ├── youtube/            # YouTube API client
│   ├── downloader/         # yt-dlp wrapper
│   ├── cutter/             # ffmpeg wrapper
│   ├── uploader/           # YouTube upload
│   ├── fetcher/            # Processo 1: busca vídeos
│   ├── processor/          # Processo 2: cria shorts
│   ├── scheduler/          # Agendador cron
│   └── control/            # Processo 3: API HTTP
├── scripts/                # Scripts de setup
└── go.mod
```

## 🔧 Desenvolvimento

```bash
# Download dependencies
go mod tidy

# Run tests
go test ./...

# Build
go build -o bin/picotador cmd/picotador/main.go

# Run with custom config
./bin/picotador /path/to/config.yaml
```

## 📝 Banco de Dados

O schema é criado automaticamente na inicialização. Tabelas principais:

- **channels**: Canais monitorados
- **videos**: Vídeos encontrados (único por channel_id + video_id)
- **shorts**: Shorts gerados e status de upload
- **logs**: Logs do sistema
- **process_control**: Estado dos processos background

MySQL 8.0+ com charset utf8mb4.

## 🔐 Segurança

- Senhas e tokens em `configs/config.yaml` (não versionar!)
- Arquivo `configs/.google_password` para senha do Google (gitignored)
- Token OAuth salvo em `configs/token.json` (gitignored)

## 📄 Licença

MIT License - veja LICENSE para detalhes.

## 🤝 Contribuindo

1. Fork o projeto
2. Crie sua branch (`git checkout -b feature/nova-funcionalidade`)
3. Commit suas mudanças (`git commit -am 'Adiciona nova funcionalidade'`)
4. Push para a branch (`git push origin feature/nova-funcionalidade`)
5. Abra um Pull Request