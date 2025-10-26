# 🏆 Sistema de Leilões em Go

## Visão Geral

Este projeto implementa um sistema de leilões em tempo real utilizando **Go** e **MongoDB**. A aplicação permite:

- Cadastro de itens para leilão com detalhes completos
- Encerramento automático de leilões baseado em tempo
- Consulta flexível de leilões por diversos critérios
- Interface RESTful para integração simplificada

Desenvolvido como projeto prático, este sistema demonstra:

- Arquitetura limpa e manutenível em Go
- Uso eficiente de goroutines para tarefas concorrentes
- Integração robusta com MongoDB
- Testes automatizados de ponta a ponta
- Boas práticas de documentação de API

---

## 🛠 Stack Tecnológica

- **Backend**: Go (Golang) 1.21+
- **Banco de Dados**: MongoDB (versão 7+)
- **Containerização**: Docker (opcional para desenvolvimento)
- **Gerenciamento de Dependências**: Go Modules
- **Testes**: Testes de integração com banco real

---

## ⚡ Principais Funcionalidades

### Gerenciamento de Leilões
- **Cadastro de Itens**: Registre produtos para leilão informando nome, categoria, descrição e condição
- **Busca Avançada**: Filtre leilões por status, categoria ou nome do produto
- **Consulta Detalhada**: Acesse informações completas de qualquer leilão através do ID

### Automatização
- **Encerramento Inteligente**: Sistema automático que finaliza leilões ao término do prazo
- **Monitoramento em Tempo Real**: Acompanhamento contínuo do status dos leilões
- **Logs Detalhados**: Registro completo de todas as operações importantes

### API RESTful
- **Endpoints Intuitivos**: Padrão REST para fácil integração
- **Respostas Padronizadas**: Formato consistente para sucesso e erros
- **Documentação Clara**: Especificações precisas para cada endpoint

---

## 🚀 Configuração do Ambiente

### Requisitos Mínimos
- Go 1.21 ou superior
- MongoDB 7.0+ (local ou remoto)
- Git (para clonar o repositório)

### Iniciando o Banco de Dados

Para desenvolvimento local, você pode usar o MongoDB via Docker:

```bash
docker run --name leilao-db -p 27017:27017 -d mongo:7
```

### Instalação

1. Clone o repositório:
```bash
git clone https://github.com/seu-usuario/leilao-goexpert.git
cd leilao-goexpert
```

2. Instale as dependências:
```bash
go mod download
```

3. Inicie a aplicação:
```bash
go run cmd/auction/main.go
```

A API estará disponível em `http://localhost:8080`

---

## 🧪 Suíte de Testes

O projeto inclui testes abrangentes para garantir a qualidade do código:

- Testes de unidade para lógica de negócios
- Testes de integração com banco de dados real
- Cobertura de testes para os principais componentes

### Executando os Testes

Para rodar todos os testes:
```bash
go test -v ./...
```

Testes específicos podem ser executados com:
```bash
# Testes de integração
go test -v ./internal/infra/database/auction

# Teste de fechamento automático
go test -v ./internal/infra/database/auction -run TestAuctionAutoClose
```

> Importante: Certifique-se de ter o MongoDB rodando localmente antes de executar os testes de integração.

---

## 🖥 Exemplos de Uso da API

### 1. Criar Novo Leilão
```bash
curl -X POST http://localhost:8080/auction \
  -H "Content-Type: application/json" \
  -d '{
    "product_name": "Smartphone Premium",
    "category": "Celulares",
    "description": "Modelo top de linha, com garantia",
    "condition": 1
  }'
```

### 2. Listar Leilões Ativos
```bash
# Listar todos os leilões ativos
curl "http://localhost:8080/auction?status=0"

# Filtrar por categoria
curl "http://localhost:8080/auction?status=0&category=Eletrônicos"
```

### 3. Detalhes de um Leilão
```bash
# Substitua :auctionId pelo ID real
curl "http://localhost:8080/auction/507f1f77bcf86cd799439011"
```

---

## 📂 Organização do Código

O projeto segue uma arquitetura limpa (Clean Architecture) com as seguintes camadas:

```
.
├── cmd/                    # Ponto de entrada da aplicação
│   └── auction/
│       └── main.go        # Configuração e inicialização
│
├── internal/               # Código interno do domínio
│   ├── entity/             # Entidades de negócio
│   │   ├── auction/        # Lógica de domínio de leilões
│   │   ├── bid/            # Lógica de lances
│   │   └── user/           # Gerenciamento de usuários
│   │
│   ├── usecase/            # Casos de uso (regras de negócio)
│   │   ├── auction/        # Operações de leilão
│   │   ├── bid/            # Processamento de lances
│   │   └── user/           # Lógica de usuários
│   │
│   └── infra/              # Implementações concretas
│       ├── api/            # Controladores HTTP
│       └── database/       # Camada de persistência
│
├── configuration/          # Configurações do sistema
│   ├── database/           # Conexão com banco de dados
│   ├── logger/             # Configuração de logs
│   └── rest_err/           # Tratamento de erros HTTP
│
├── go.mod                  # Gerenciamento de dependências
└── README.md               # Documentação principal
```

---

## ⚙️ Variáveis de Ambiente

A aplicação pode ser configurada através das seguintes variáveis de ambiente:

| Variável | Finalidade | Padrão | Exemplo |
|----------|------------|--------|---------|
| `AUCTION_INTERVAL` | Duração padrão dos leilões | `5m` | `10m`, `30m` |
| `AUCTION_CHECK_INTERVAL` | Intervalo de verificação de leilões | `30s` | `1m`, `15s` |
| `MONGO_URI` | String de conexão do MongoDB | `mongodb://localhost:27017` | `mongodb://user:pass@host:27017` |
| `MONGO_DB` | Nome do banco de dados | `auctions` | `leilao_prod` |
| `PORT` | Porta da aplicação | `8080` | `3000`, `5000` |
---

## 📜 Sistema de Logs

A aplicação registra eventos importantes para monitoramento:

- **Operações de Leilão**: 
  - Criação: `Novo leilão criado: {ID}`
  - Atualização: `Leilão {ID} atualizado com sucesso`
  - Encerramento: `Leilão {ID} finalizado automaticamente`

- **Monitoramento**:
  - Início: `Serviço de monitoramento iniciado`
  - Parada: `Monitoramento encerrado`
  - Verificação: `Verificando leilões ativos`

- **Erros**:
  - `Erro ao processar leilão {ID}: {erro}`
  - `Falha na conexão com o banco de dados`

---

## 🎯 Considerações Finais

Este projeto foi desenvolvido para demonstrar:

- Implementação de um sistema de leilões escalável em Go
- Uso eficiente de concorrência com goroutines
- Boas práticas de desenvolvimento de APIs RESTful
- Testes automatizados abrangentes
- Documentação clara e objetiva

### Próximos Passos

- Implementar autenticação de usuários
- Adicionar sistema de notificações em tempo real
- Desenvolver interface web
- Configurar métricas e monitoramento

### Contribuição

Contribuições são bem-vindas! Sinta-se à vontade para abrir issues e enviar pull requests.