# Backend — diagramas de classes (antes e depois)

## Antes da refatoração

```mermaid
classDiagram
    direction LR

    namespace Domain {
        class DomainPlan {
            <<domain/plan>>
            +Valid() bool
            +Transition(from, to) error
        }
        class DomainTask {
            <<domain/task>>
            +Valid() bool
            +Transition(from, to) error
        }
        class DomainID {
            <<domain/id>>
            +New() string
        }
    }

    namespace Application {
        class AppTypes {
            <<application/plan/service.go>>
            Plan
            Task
            Dependency
            Event
            TaskLog
            Aggregate
            TaskDetail
        }
        class Repository {
            <<interface>>
            +ListPlans(ctx)
            +ListRunningTasks(ctx, limit)
            +GetPlan(ctx, id)
            +GetTaskDetail(ctx, planID, taskID)
            +GetTask(ctx, taskID)
            +CreatePlan(ctx, title, description, actor)
            +CreateTask(ctx, planID, title, spec, position, actor)
            +AddDependency(ctx, taskID, dependsOnID, actor)
            +RemoveDependency(ctx, taskID, dependsOnID, actor)
            +AssignTask(ctx, taskID, agent, actor)
            +SetTaskResult(ctx, taskID, result, agent, actor)
            +AddTaskLog(ctx, taskID, level, message, agent, metadata)
            +TransitionPlan(ctx, id, status, actor)
            +TransitionTask(ctx, id, agent, status, actor)
        }
        class Service {
            <<struct>>
            -repository Repository
            +ListPlans(ctx)
            +GetPlan(ctx, id)
            +CreatePlan(ctx, ...)
            +CreateTask(ctx, ...)
            +TransitionPlan(ctx, ...)
            +TransitionTask(ctx, ...)
            +AssignTask(ctx, ...)
            +SetTaskResult(ctx, ...)
            +AddTaskLog(ctx, ...)
            +AddDependency(ctx, ...)
            +RemoveDependency(ctx, ...)
        }
        AppTypes ..> Repository : tipos dos métodos
        Service --> Repository : delega
    }

    namespace HTTP {
        class HTTPServer {
            <<struct http/server.go>>
            -service *planapp.Service
            +Handler() http.Handler
            +listPlans(w, r)
            +getPlan(w, r)
            +cliPlans(w, r)
            +cliPlanCommands(w, r)
            +cliTaskCommands(w, r)
            +decodeJSON(w, r, target)
            +writeJSON(w, status, value)
            +writeError(w, err)
            +methodNotAllowed(w, method)
            +withJSONHeaders(next)
        }
    }

    namespace SQLite {
        class Store {
            <<struct sqlite/store.go>>
            -db *sql.DB
            +Open(ctx, path)
            +Close() error
            -migrate(ctx) error
            +CreatePlan(ctx, title, description)
            +CreateTask(ctx, planID, title, spec, position)
            +AssignTask(ctx, taskID, worker)
            +AddDependency(ctx, taskID, dependsOnID)
            +TransitionPlan(ctx, planID, status)
            +TransitionTask(ctx, taskID, worker, status)
            -insertEvent(ctx, tx, taskID, type, payload, now)
        }
        class SQLiteRepository {
            <<struct sqlite/repository.go>>
            -store *Store
            +ListPlans(ctx)
            +ListRunningTasks(ctx, limit)
            +GetPlan(ctx, planID)
            +GetTaskDetail(ctx, planID, taskID)
            +GetTask(ctx, taskID)
            +CreatePlan(ctx, ...)
            +CreateTask(ctx, ...)
            +AddDependency(ctx, ...)
            +RemoveDependency(ctx, ...)
            +AssignTask(ctx, ...)
            +SetTaskResult(ctx, ...)
            +AddTaskLog(ctx, ...)
            +TransitionPlan(ctx, ...)
            +TransitionTask(ctx, ...)
            -verifyAgent(ctx, taskID, agent)
            -recordPlanEvent(ctx, ...)
            -parseStoredTime(value)
        }
    }

    class Main {
        <<arquivo src/main.go>>
        +main()
        +healthHandler(w, r)
        +portFromArgs() int
    }

    HTTPServer --> Service : chama casos de uso
    Service --> Repository : porta
    SQLiteRepository ..|> Repository : implementa
    SQLiteRepository --> Store : usa Store
    Store --> DomainPlan : valida transições
    Store --> DomainTask : valida transições
    Store --> DomainID : gera IDs
    SQLiteRepository --> DomainID : gera IDs
    Main --> HTTPServer : compõe
    Main --> SQLiteRepository : compõe
    Main --> Store : abre banco
    Main ..> HTTPServer : healthHandler local duplicado
```

### Problemas estruturais representados no diagrama "antes"

- `HTTPServer` concentra roteamento manual, validação de método, CORS, JSON, erros e todos os endpoints.
- `Service` e todos os tipos/DTOs convivem no mesmo arquivo e dependem de uma porta grande.
- `Store` mistura infraestrutura (conexão/migrações) com regras de domínio e comandos de persistência.
- `Store` e `SQLiteRepository` se sobrepõem na gravação de estado/eventos, com transações e regras espalhadas.
- `Main` também contém health handler e parsing de configuração.

---

## Depois da refatoração

```mermaid
classDiagram
    direction LR

    namespace Domain {
        class DomainPlan {
            <<domain/plan/plan.go>>
            +Valid() bool
            +Transition(from, to) error
        }
        class DomainTask {
            <<domain/task/task.go>>
            +Valid() bool
            +Transition(from, to) error
        }
        class TaskRules {
            <<domain/task/rules.go>>
            +AuthorizeWorker(assignedTo, worker) error
            +ValidateReady(incompleteDependencies) error
            +EventType(from, to) string
        }
        class DomainID {
            <<domain/id/id.go>>
            +New() string
        }
    }

    namespace Application {
        class AppTypes {
            <<application/plan/types.go>>
            Plan
            Task
            Dependency
            Event
            TaskLog
            Aggregate
            TaskDetail
        }
        class AppRepository {
            <<interface types.go>>
            +ListPlans(ctx)
            +GetPlan(ctx, id)
            +GetTask(ctx, taskID)
            +CreatePlan(ctx, title, description, actor)
            +CreateTask(ctx, planID, title, spec, position, actor)
            +TransitionPlan(ctx, id, status, actor)
            +TransitionTask(ctx, id, agent, status, actor)
            +AddDependency(ctx, taskID, dependsOnID, actor)
            +RemoveDependency(ctx, taskID, dependsOnID, actor)
            +AssignTask(ctx, taskID, agent, actor)
            +SetTaskResult(ctx, taskID, result, agent, actor)
            +AddTaskLog(ctx, taskID, level, message, agent, metadata)
        }
        class AppErrors {
            <<application/plan/errors.go + helpers.go>>
            ErrNotFound
            ErrValidation
            ErrForbidden
            ErrConflict
            +Validationf(...)
            +Conflictf(...)
            +Forbiddenf(...)
        }
        class Service {
            <<struct service.go>>
            -repository Repository
        }
        class Queries {
            <<queries/service.go>>
            ListPlans()
            GetPlan()
            GetTaskDetail()
            GetTask()
        }
        class PlanUseCases {
            <<plans.go>>
            CreatePlan()
            TransitionPlan()
        }
        class TaskUseCases {
            <<tasks.go>>
            CreateTask()
            TransitionTask()
            AssignTask()
            SetTaskResult()
            AddTaskLog()
        }
        class DependencyUseCases {
            <<dependencies.go>>
            AddDependency()
            RemoveDependency()
        }
        Queries ..> Service : métodos de Service
        PlanUseCases ..> Service : métodos de Service
        TaskUseCases ..> Service : métodos de Service
        DependencyUseCases ..> Service : métodos de Service
        Service --> AppRepository : usa porta
        Service --> AppErrors : retorna erros tipados
        Service --> AppTypes : usa tipos da porta
    }

    namespace HTTP {
        class HTTPServer {
            <<struct server.go>>
            -service Service
            +Handler() http.Handler
        }
        class HTTPService {
            <<interface service.go>>
            +ListPlans(ctx)
            +ListRunningTasks(ctx, limit)
            +GetPlan(ctx, id)
            +GetTaskDetail(ctx, planID, taskID)
            +GetTask(ctx, taskID)
            +CreatePlan(ctx, ...)
            +CreateTask(ctx, ...)
            +AddDependency(ctx, ...)
            +RemoveDependency(ctx, ...)
            +AssignTask(ctx, ...)
            +SetTaskResult(ctx, ...)
            +AddTaskLog(ctx, ...)
            +TransitionPlan(ctx, ...)
            +TransitionTask(ctx, ...)
        }
        class PlanHandlers {
            <<plan_handlers.go>>
            +handlePlans(w, r)
            +handlePlanRoute(w, r)
        }
        class CLIPlanHandlers {
            <<cli_plan_handlers.go>>
            +handleCLIPlans(w, r)
            +handleCLIPlanRoute(w, r)
        }
        class CLITaskHandlers {
            <<cli_task_handlers.go>>
            +handleCLITaskRoute(w, r)
            +handleTaskDependencies(w, r, ...)
        }
        class RequestHelpers {
            <<request.go>>
            +decodeJSON(w, r, target) bool
            +pathSegments(path, prefix)
            +requireMethod(w, r, allowed...)
        }
        class ResponseHelpers {
            <<response.go>>
            +writeJSON(w, status, value)
            +writeErrorStatus(w, status, code, message)
            +writeError(w, err)
        }
        class Middleware {
            <<server.go>>
            +withJSONHeaders(next)
            +handleNotFound(w, r)
        }
        class HealthHandler {
            <<health.go>>
            +HealthHandler(w, r)
        }
        HTTPServer --> HTTPService : depende da abstração
        HTTPServer ..> PlanHandlers : métodos
        HTTPServer ..> CLIPlanHandlers : métodos
        HTTPServer ..> CLITaskHandlers : métodos
        PlanHandlers ..> RequestHelpers
        PlanHandlers ..> ResponseHelpers
        CLIPlanHandlers ..> RequestHelpers
        CLIPlanHandlers ..> ResponseHelpers
        CLITaskHandlers ..> RequestHelpers
        CLITaskHandlers ..> ResponseHelpers
        HTTPServer ..> Middleware : envolve mux
    }

    namespace SQLite {
        class Store {
            <<struct store.go>>
            -db *sql.DB
            +Open(ctx, path)
            +Close() error
        }
        class Migrations {
            <<migrations.go>>
            migrationList
            +migrate(ctx) error
        }
        class SQLiteRepository {
            <<struct repository.go>>
            -store *Store
            +parseStoredTime(value)
        }
        class PlanPersistence {
            <<plans.go>>
            ListPlans()
            ListRunningTasks()
            GetPlan()
            CreatePlan()
            TransitionPlan()
        }
        class TaskPersistence {
            <<tasks.go>>
            GetTask()
            GetTaskDetail()
            CreateTask()
            AssignTask()
            SetTaskResult()
            TransitionTask()
            authorizeWorker()
        }
        class DependencyPersistence {
            <<dependencies.go>>
            AddDependency()
            RemoveDependency()
            dependencyPathExists()
        }
        class LogPersistence {
            <<logs.go>>
            AddTaskLog()
        }
        class EventHelpers {
            <<events.go>>
            +insertAggregateEvent(...)
            +insertLifecycleEvent(...)
        }
        Store --> Migrations : executa na abertura
        SQLiteRepository --> Store : usa conexão
        PlanPersistence ..> SQLiteRepository : métodos de SQLiteRepository
        TaskPersistence ..> SQLiteRepository : métodos de SQLiteRepository
        DependencyPersistence ..> SQLiteRepository : métodos de SQLiteRepository
        LogPersistence ..> SQLiteRepository : métodos de SQLiteRepository
        PlanPersistence ..> EventHelpers : grava eventos na transação
        TaskPersistence ..> EventHelpers : grava eventos na transação
        DependencyPersistence ..> EventHelpers : grava eventos na transação
        LogPersistence ..> EventHelpers : grava eventos na transação
        TaskPersistence ..> DomainTask : AuthorizeWorker/ValidateReady/EventType
        PlanPersistence ..> DomainPlan : Transition
        SQLiteRepository ..> DomainID : gera IDs
    }

    namespace Infrastructure {
        class Config {
            <<infrastructure/config/config.go>>
            +Load(args, lookupEnv) (Config, error)
        }
    }

    class Main {
        <<arquivo src/main.go>>
        +main()
        +newHandler(api) http.Handler
    }

    HTTPService <|.. Service : implementada por *planapp.Service
    AppRepository <|.. SQLiteRepository : implementa Repository
    Main --> Config : carrega configuração
    Main --> Store : abre banco
    Main --> SQLiteRepository : compõe repositório
    Main --> Service : compõe casos de uso
    Main --> HTTPServer : compõe API
    Main --> HealthHandler : registra /health
}

    note for HTTPService "Implementada por *planapp.Service sem importar HTTP"
    note for SQLiteRepository "Implementa application/plan.Repository; Store só cuida de conexão e migrações"
    note for TaskRules "Regras puras testadas sem SQLite"
    note for EventHelpers "Estado e eventos são gravados na mesma transação"
```

### Principais mudanças visíveis no diagrama "depois"

- `HTTPServer` depende da interface `HTTPService` (inversão para testes com fake) e foi dividido por arquivos de responsabilidade.
- `ResponseHelpers.writeError` centraliza o mapeamento de erros tipados para HTTP.
- `Service` foi separado dos tipos, erros e casos de uso por domínio (`plans`, `tasks`, `dependencies`, `queries`).
- `Store` cuida apenas de conexão; `Migrations` é responsável pelo versionamento.
- `SQLiteRepository` concentra a persistência, com arquivos por agregado e helpers de evento compartilhados.
- Regras de domínio (`TaskRules` e `Transition`) deixaram de depender de SQLite.
- `Main` ficou restrito à composição, com configuração extraída para `Config`.
