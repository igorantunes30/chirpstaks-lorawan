# Chirpstack LoRaWAN System

Sistema de planejamento e monitoramento de redes IoT LoRaWAN baseado em ChirpStack.

## Estrutura

- **chirpstack-docker/** — orquestração Docker do ChirpStack (network server, gateway bridge, configurações regionais).
- **chirpstack-rest-api/** — API REST em Go sobre o ChirpStack (gRPC → HTTP).
- **chirpstack-simulator/** — simulador de dispositivos/gateways LoRaWAN em Go.
- **rak-basicstation/** — imagem/runner do LoRa Basic Station para gateways RAK.
- **dashboard/** — dashboard web (Python + HTML) que consome a REST API e exibe métricas do dispositivo.

## Requisitos

- Docker e Docker Compose
- Go (para rest-api e simulator, se for compilar localmente)
- Python 3 (para o dashboard)

## Configuração

Copie `.env.example` para `.env` e ajuste os valores:

```bash
cp .env.example .env
```

Variáveis:

| Variável | Descrição |
|---|---|
| `CHIRPSTACK_REST` | URL base da REST API do ChirpStack (ex: `http://localhost:8090`) |
| `DEV_EUI` | EUI do dispositivo monitorado pelo dashboard |
| `GITHUB_TOKEN` | token pessoal usado para push neste repositório |
| `GITHUB_REPO` | URL do repositório remoto |

O dashboard também precisa de um `dashboard/apikey.txt` com o JWT de API key do ChirpStack (não versionado).

## Subindo o ChirpStack

```bash
cd chirpstack-docker
docker compose up -d
```

## Rodando o dashboard

```bash
cd dashboard
python3 server.py
```

## Simulador

```bash
cd chirpstack-simulator
go run ./cmd
```
