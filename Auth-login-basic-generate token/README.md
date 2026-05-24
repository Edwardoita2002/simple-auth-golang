# auth-go

Proyecto de ejemplo en Go para autenticación y almacenamiento en PostgreSQL.

## Resumen
Servicio API en Go que gestiona usuarios y autenticación. Arquitectura simple con `cmd` para la entrada de la aplicación y `internal` para la lógica de negocio y almacenamiento.

## Tecnologías
- Go (módulos)
- PostgreSQL
- Docker / docker-compose

## Estructura del proyecto
- `docker-compose.yaml` - orquesta servicios (p. ej. PostgreSQL).
- `go.mod`, `go.sum` - módulos de Go.
- `cmd/api/main.go` - punto de entrada del servicio API.
- `internal/api/api.go` - definición de handlers / servidor.
- `internal/api/auth.go` - lógica de autenticación.
- `internal/store/storage.go` - interfaz y constructor del storage.
- `internal/store/users.go` - implementación/queries de usuarios.

## Requisitos
- Go 1.20+ (o la versión definida en `go.mod`)
- Docker y Docker Compose (opcional, recomendado para PostgreSQL)
- Git

## Variables de entorno (ejemplo)
Configurar conexión a la base de datos (ajustar según `docker-compose.yaml`):
- `DATABASE_URL` — p. ej. `postgres://user:password@localhost:5432/authdb?sslmode=disable`
- Otros settings de JWT, puertos, etc., según implementación.

## Instalación
1. Clonar el repositorio:
```bash
git clone git@github.com:FuenRob/auth-go.git
cd auth-go
```

2. Descargar dependencias:
```bash
go mod download
```

## Ejecutar con Docker Compose
1. Levantar servicios:
```bash
docker-compose up -d
```

2. Esperar a que PostgreSQL esté listo y configurar `DATABASE_URL` si es necesario.
3. Ejecutar la API:
```bash
go run cmd/api/main.go
```
o compilar:
```bash
go build -o bin/api cmd/api/main.go
./bin/api
```

(En PowerShell usar `.\bin\api.exe` para ejecutar el binario).
