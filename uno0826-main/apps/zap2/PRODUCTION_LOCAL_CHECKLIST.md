# Checklist de Producao Local (Sem Docker)

## 1) Pre-requisitos
- Node.js 20+ instalado (`node -v`)
- npm funcional (`npm -v`)
- Go 1.22+ instalado (`go version`)
- PostgreSQL ativo localmente na porta `5432`
- Banco `manifest_db` criado e acessivel com o `DATABASE_URL`

## 2) Ambiente
- Copiar e ajustar [`.env.production`](C:/Users/almir/Desktop/meu-projeto-ia%20(8)/meu-projeto-ia/.env.production)
- Trocar:
  - `DASHBOARD_PASS`
  - `ADAPTER_TOKEN`
  - `GEMINI_API_KEY` (e outras chaves se usar OpenAI/NVIDIA)
- Ativar login Codex CLI (uma vez na maquina):
  - `codex login`
- Confirmar:
  - `DATABASE_URL` correto
  - `ADAPTER_INTERNAL_URL=http://localhost:3001`
  - `REACT_APP_API_URL=http://localhost:8080`
  - `AUTO_REPLY_ENABLED=true`
  - `CODEX_MODEL=gpt-5.4-mini`

## 3) Subida dos servicos
- Rodar:
  - `powershell -ExecutionPolicy Bypass -File .\scripts\start-local-production.ps1`

## 4) Validacao
- Rodar:
  - `powershell -ExecutionPolicy Bypass -File .\scripts\healthcheck-local.ps1`
- Esperado:
  - Frontend `200` em `http://localhost:3000`
  - Backend `200` em `http://localhost:8080/healthz`
  - Adapter `200` em `http://localhost:3001/healthz`
  - Sessao WhatsApp via backend `200` em `/api/v1/system/adapter/session`

## 5) Operacao diaria
- Logs:
  - `logs/backend.log`
  - `logs/adapter.log`
  - `logs/frontend.log`
- Parar tudo:
  - `powershell -ExecutionPolicy Bypass -File .\scripts\stop-local-production.ps1`

## 6) QR Code e WhatsApp
- Abrir dashboard em `http://localhost:3000`
- O QR aparece no card de WhatsApp quando status = `qr_pending`
- Se status ficar `auth_failure`:
  - parar com `stop-local-production.ps1`
  - iniciar novamente com `start-local-production.ps1`
