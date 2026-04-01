
# 🚀 MANIFEST-ARCHITECT: Reconstrução do Núcleo de Gestão de IA

Este projeto representa a reconstrução da plataforma "Eliane Chatbot", re-arquitetada de um monolítico Node.js para uma solução de microserviços em Go, seguindo o padrão de Arquitetura Hexagonal. A principal motivação é desacoplar a lógica de negócios central (Lead Scoring, Funil de Vendas) das dependências externas (API do WhatsApp, API do Gemini).

A nova arquitetura garante escalabilidade, manutenibilidade e resiliência, permitindo que o core de negócios em Go seja agnóstico à plataforma de mensagens (WhatsApp, Telegram, etc.) e à tecnologia de persistência.

## ⚙️ Arquitetura da Solução

*   **Go Backend (Gin/GORM):** O núcleo da aplicação. Ele implementa toda a lógica de negócios, gestão de dados (funil, contatos, mídias) e a API REST para o frontend.
*   **Node.js WhatsApp Adapter:** Um microserviço leve em Node.js (com `whatsapp-web.js`) que atua como um "Adapter" no modelo hexagonal. Ele recebe mensagens do WhatsApp e as envia para o Go Backend via HTTP/REST. Da mesma forma, recebe comandos do Go Backend para enviar mensagens.
*   **PostgreSQL Database:** Banco de dados relacional robusto para armazenar contatos, conversas e dados do funil.
*   **React Frontend (Tailwind CSS):** Interface de usuário para monitoramento em tempo real, gestão de configurações do agente de IA e visualização de analytics.

## 🛠️ Como Rodar o Projeto (Docker Compose)

Este projeto utiliza o Docker Compose para orquestrar o Go Backend, o Node.js WhatsApp Adapter e o banco de dados PostgreSQL.

1.  **Pré-requisitos:**
    *   Docker e Docker Compose instalados.
    *   Chave de API do Google Gemini (necessária para a IA).

2.  **Configuração do Ambiente:**
    *   Crie um arquivo `.env` na raiz do projeto, com base no `.env.example`. Preencha as variáveis de ambiente, especialmente a chave do Gemini e as credenciais do dashboard.
    *   **Importante:** A chave do Gemini é usada tanto pelo Go Backend (para o motor de decisão) quanto pelo Node.js Adapter (para a API de chat).

3.  **Execução:**

    ```bash
    # 1. Copie o arquivo de exemplo para .env
    cp .env.example .env

    # 2. Edite o arquivo .env com suas chaves e credenciais
    # 3. Construa e inicie todos os serviços
    docker-compose up --build
    ```

4.  **Acesso à Aplicação:**

    *   **Dashboard:** Acesse `http://localhost:3000` no seu navegador.
    *   **WhatsApp Web:** O Node.js Adapter iniciará e exibirá um código QR no console. Siga as instruções para escanear com seu celular.
    *   **API Go Backend:** `http://localhost:8080/api/v1`

## 📦 Estrutura do Projeto

```
manifest-architect/
├── backend/                        # Go Backend (Core Business Logic)
│   ├── cmd/api/                    # Entry point do servidor Go (main.go)
│   ├── internal/                   # Camadas internas da arquitetura hexagonal
│   │   ├── handlers/               # Rotas HTTP e validação de requisições
│   │   ├── models/                 # Definição dos modelos de dados (structs)
│   │   ├── repository/             # Implementações de acesso a dados (PostgreSQL/GORM)
│   │   ├── services/               # Lógica de negócio (Lead Engine, Media Management)
│   │   └── core/                   # Definição de interfaces (Ports) para desacoplamento
│   ├── pkg/database/               # Configuração da conexão com o PostgreSQL
│   └── go.mod                      # Dependências Go (Gin, GORM, etc.)
├── whatsapp-adapter/               # Node.js Adapter (Interface com WhatsApp Web)
│   ├── index.js                    # Cliente whatsapp-web.js e ponte HTTP para o backend Go
│   └── package.json                # Dependências Node.js (whatsapp-web.js, axios, express)
├── frontend/                       # React Frontend (Dashboard)
│   ├── src/
│   │   ├── pages/Dashboard.js      # Painel principal
│   │   ├── pages/Config.js         # Configuração do agente de IA
│   │   └── components/             # Componentes de UI (Cards, Gráficos)
│   ├── public/index.html           # HTML de entrada do React
│   └── tailwind.config.js          # Configuração do Tailwind CSS
├── docker-compose.yml              # Orquestração de todos os serviços
├── .env.example                    # Variáveis de ambiente
└── .gitignore                      # Arquivo .gitignore padrão
```


## Producao local sem Docker (Windows/PowerShell)

1. Ajuste o arquivo `.env.production`.
2. Suba tudo com:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\start-local-production.ps1
```

3. Rode o healthcheck:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\healthcheck-local.ps1
```

4. Para encerrar:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\stop-local-production.ps1
```

Checklist completo: `PRODUCTION_LOCAL_CHECKLIST.md`
