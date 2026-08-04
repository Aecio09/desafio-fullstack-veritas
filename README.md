# Mini Kanban de Tarefas

Aplicação fullstack simples de um quadro Kanban com três colunas fixas: **A Fazer**, **Em Progresso** e **Concluídas**.

- **Frontend:** React + Vite
- **Backend:** Go (apenas stdlib)

## Estrutura do projeto

```
/backend     API REST em Go + testes
/frontend    Aplicação React
/docs        Diagramas de User Flow e Fluxo de Dados
```

## Como rodar

### Backend

Pré-requisito: Go 1.21 ou superior.

```bash
cd backend
go run .
```

O servidor sobe em `http://localhost:8080`. As tarefas são persistidas em `tasks.json` (gerado automaticamente ao lado do binário).

Testes:

```bash
go test ./...
```

### Frontend

Pré-requisito: Node.js 18 ou superior.

```bash
cd frontend
npm install
npm run dev
```

A aplicação abre em `http://localhost:5173` e se comunica com a API em `http://localhost:8080`.

## Endpoints da API

| Método | Rota         | Descrição                |
| ------ | ------------ | ------------------------ |
| GET    | `/tasks`     | Lista todas as tarefas   |
| POST   | `/tasks`     | Cria uma tarefa          |
| PUT    | `/tasks/:id` | Atualiza uma tarefa      |
| DELETE | `/tasks/:id` | Exclui uma tarefa        |

Exemplo de body:

```json
{
  "title": "Estudar Go",
  "description": "Ler a documentação oficial",
  "status": "a_fazer"
}
```

Status válidos: `a_fazer`, `em_progresso`, `concluida`.

## Decisões técnicas

- **Backend apenas com a biblioteca padrão do Go** (`net/http`): evita dependências externas e mantém a API simples e leve.
- **Armazenamento em memória com persistência em arquivo JSON**: a cada mudança as tarefas são gravadas em `tasks.json`, então os dados sobrevivem ao reinício do servidor. Um `sync.Mutex` protege o acesso concorrente à lista.
- **Validações no backend**: título obrigatório e status dentro da lista de valores permitidos.
- **CORS liberado** para o frontend rodar em outra porta.
- **Frontend sem bibliotecas de UI**: drag and drop feito com a API nativa de HTML5 e estilos em CSS puro, mantendo o projeto enxuto.
- **Atualização otimista** ao mover tarefas entre colunas: o card muda de coluna imediatamente e, em caso de erro, a interface volta ao estado anterior.

## Limitações conhecidas

- Persistência em arquivo JSON não é adequada para escala ou múltiplas instâncias do servidor.
- Os IDs são incrementais e podem colidir se o arquivo for editado manualmente.
- O drag and drop é suportado apenas em desktop (touch não é suportado).

## Melhorias futuras

- Migrar para um banco de dados real (ex.: SQLite ou Postgres).
- Autenticação e tarefas por usuário.
- Filtros e busca de tarefas.
- Ordenda de tarefas dentro de uma mesma coluna (drag and drop ordenado).
- Deploy com Docker.

## Documentação

- `docs/user-flow.png` – fluxo de uso do sistema.
- `docs/data-flow.png` – interação entre frontend, API e persistência.
