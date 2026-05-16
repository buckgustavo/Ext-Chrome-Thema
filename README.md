# 🎨 Chrome Theme Studio

Aplicação web em **Go** com **Clean Architecture** para criar, gerenciar e exportar temas personalizados para o Chrome, com suporte a filtro de luz noturna.

---

## 🏗️ Arquitetura

```
chrome-theme-extension/
├── cmd/
│   └── server/
│       └── main.go                  ← Ponto de entrada
├── internal/
│   ├── domain/                      ← Regras de negócio puras
│   │   ├── entities/
│   │   │   └── theme.go             ← Entidades do domínio
│   │   ├── repositories/
│   │   │   └── interfaces.go        ← Contratos (interfaces)
│   │   └── usecases/
│   │       └── theme_usecase.go     ← Casos de uso
│   └── infrastructure/              ← Detalhes de implementação
│       ├── handlers/
│       │   └── theme_handler.go     ← Handlers HTTP + Roteamento
│       └── repositories/
│           └── memory.go            ← Repositório em memória
└── web/
    ├── static/                      ← Arquivos estáticos (CSS, JS, ícones)
    └── templates/
        └── index.html               ← SPA principal (PT-BR)
```

### Camadas (Clean Architecture)

| Camada | Responsabilidade |
|--------|-----------------|
| **Domain/Entities** | Estruturas de dados puras (`Theme`, `NightLightConfig`, `UserPreferences`) |
| **Domain/Repositories** | Interfaces que definem contratos de persistência |
| **Domain/UseCases** | Lógica de negócio: criar tema, ativar tema, luz noturna |
| **Infrastructure/Handlers** | HTTP handlers + roteador com `net/http` padrão |
| **Infrastructure/Repositories** | Implementação em memória (facilmente substituível por SQLite/PostgreSQL) |

---

## 🚀 Como Executar

### Pré-requisitos
- Go 1.22+

### Instalação

```bash
git clone <repo>
cd chrome-theme-extension
go mod download
```

### Executar

```bash
go run ./cmd/server/main.go
```

Acesse: **http://localhost:8080**

---

## 🌟 Funcionalidades

### 🎨 Temas
- Criar temas personalizados com 7 cores configuráveis
- Pré-visualização em tempo real no editor
- Mock de navegador para visualizar o tema aplicado
- Ativar, editar e remover temas
- 4 temas pré-instalados

### 🌙 Luz Noturna
- Ativar/desativar manualmente
- Modo automático com horário configurável
- Intensidade e cor do overlay ajustáveis
- Pré-visualização em tempo real

### ♿ Acessibilidade
- Temas otimizados para 4 tipos de daltonismo:
  - Deuteranopia (vermelho-verde)
  - Protanopia (insensível ao vermelho)
  - Tritanopia (azul-amarelo)
  - Alto Contraste

### 📦 Exportar Extensão
- Gera `manifest.json` pronto para instalar no Chrome
- Instruções de instalação integradas
- Pré-visualização do JSON gerado

---

## 🔌 API REST

| Método | Rota | Descrição |
|--------|------|-----------|
| `GET` | `/api/temas` | Listar todos os temas |
| `POST` | `/api/temas` | Criar novo tema |
| `PUT` | `/api/temas/{id}` | Atualizar tema |
| `DELETE` | `/api/temas/{id}` | Remover tema |
| `POST` | `/api/temas/{id}/ativar` | Ativar tema |
| `GET` | `/api/preferencias` | Obter preferências |
| `PUT` | `/api/preferencias/luz-noturna` | Atualizar luz noturna |

---

## 🔧 Extensão para o Chrome

Após baixar o `manifest.json` gerado:

1. Acesse `chrome://extensions`
2. Ative **Modo do desenvolvedor**
3. Clique em **Carregar sem compactação**
4. Selecione a pasta com os arquivos

---

## 🗺️ Roadmap

- [ ] Persistência com SQLite
- [ ] Publicar na Chrome Web Store
- [ ] Suporte ao Firefox (WebExtensions)
- [ ] Exportar pacote `.zip` completo
- [ ] Importar temas de arquivos JSON
- [ ] Sincronização entre dispositivos
