# go-tasks

API REST de gestión de tareas desarrollada en Go con CockroachDB.

Este es un proyecto de introducción a Go y CockroachDB que implementa un CRUD básico de tareas.

## Requisitos

- Go 1.25.4 o superior
- CockroachDB (local o en la nube)
- Git

## Configuración

1. Clonar el repositorio:
```bash
git clone https://github.com/IamNewInThis/go-tasks.git
cd go-tasks
```

2. Crear un archivo `.env` en la raíz del proyecto:
```bash
DB_DSN=postgresql://usuario:password@localhost:26257/tasks?sslmode=disable
```

Para CockroachDB Cloud, la cadena de conexión tendrá este formato:
```bash
DB_DSN=postgresql://usuario:password@host:26257/defaultdb?sslmode=verify-full
```

3. Instalar dependencias:
```bash
go mod download
```

## Base de Datos

Crear la tabla de tareas en CockroachDB:

```sql
CREATE TABLE IF NOT EXISTS tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title STRING NOT NULL,
    completed BOOL NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

## Ejecución

Ejecutar la aplicación:

```bash
go run cmd/api/main.go
```

El servidor se iniciará en `http://localhost:8080`

## Endpoints de la API

- `GET /tasks` - Obtener todas las tareas
- `GET /tasks/:id` - Obtener una tarea por ID
- `POST /tasks` - Crear una nueva tarea
- `PUT /tasks/:id` - Actualizar una tarea
- `DELETE /tasks/:id` - Eliminar una tarea

## Ejemplo de Uso

Crear una tarea:
```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Mi primera tarea","description":"Descripción de la tarea"}'
```

Listar todas las tareas:
```bash
curl http://localhost:8080/tasks
```

## Estructura del Proyecto

```
go-tasks/
├── cmd/
│   └── api/
│       └── main.go          # Punto de entrada de la aplicación
├── internal/
│   ├── config/
│   │   └── config.go        # Configuración de variables de entorno
│   ├── db/
│   │   └── db.go            # Conexión a la base de datos
│   ├── server/
│   │   └── server.go        # Configuración del servidor HTTP
│   └── task/
│       ├── handler.go       # Handlers HTTP
│       ├── model.go         # Modelo de datos
│       └── repository.go    # Capa de acceso a datos
├── go.mod                   # Dependencias del proyecto
└── README.md
```

## Tecnologías Utilizadas

- **Go** - Lenguaje de programación
- **CockroachDB** - Base de datos distribuida SQL
- **pgx/v4** - Driver de PostgreSQL para Go
- **godotenv** - Gestión de variables de entorno

## Licencia

MIT
