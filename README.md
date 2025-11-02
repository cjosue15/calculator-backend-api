# Calculator Backend API

Proyecto backend en Go que expone una API simple de calculadora (sumar, restar, multiplicar y dividir).

Nota: he supuesto que este proyecto proporciona endpoints HTTP para operaciones aritméticas básicas. Si tu `main.go` usa rutas o nombres distintos, actualiza los ejemplos de abajo.

## Requisitos

- Go 1.18+ instalado (ajusta la versión según `go.mod`).

## Instalación

Clona el repositorio y compila la aplicación:

```sh
git clone <tu-repo> && cd calculator-backend-api
go build -o calculator
```

O ejecuta directamente con:

```sh
go run main.go
```

## Ejecución

Por defecto la aplicación escuchará en un puerto (por ejemplo, `:8080`). Ajusta según tu implementación.

```sh
# Ejecutar binario
./calculator

# O con go run
go run main.go
```

## Endpoints (ejemplos)

Los siguientes endpoints son ejemplos asumidos. Adapta las rutas y los parámetros según el código real de `main.go`.

- POST /add — sumar dos números
- POST /subtract — restar dos números
- POST /multiply — multiplicar dos números
- POST /divide — dividir dos números

Ejemplo de request/response (JSON):

Request POST /add

```json
{
  "a": 4,
  "b": 5
}
```

Response

```json
{
  "result": 9
}
```

Ejemplo con curl:

```sh
curl -sS -X POST http://localhost:8080/add \
  -H "Content-Type: application/json" \
  -d '{"a":4,"b":5}'
```
