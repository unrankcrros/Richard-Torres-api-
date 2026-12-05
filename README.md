# API RESTful de Inventario de Repuestos (Go)

API RESTful desarrollada en Go utilizando los paquetes estándar `net/http` y `encoding/json` para gestionar el control de almacén automotriz en memoria.

## Modelo de Datos (`Repuesto`)

```json
{
  "id": 1,
  "sku": "REP-001",
  "descripcion": "Filtro de aceite sintético",
  "stock": 45,
  "precio": 12.50
}
```

## Ejecución del Servidor

```bash
go run main.go
```

El servidor se inicia en `http://localhost:8080`.

## Rutas Disponibles

### 1. Listar todos los repuestos
- **Método:** `GET`
- **Ruta:** `/recursos`
- **Respuesta (`200 OK`):**
```json
[
  {
    "id": 1,
    "sku": "REP-001",
    "descripcion": "Filtro de aceite sintético",
    "stock": 45,
    "precio": 12.5
  }
]
```

### 2. Obtener un repuesto por ID
- **Método:** `GET`
- **Ruta:** `/recursos/{id}`
- **Respuestas:** `200 OK` si el registro existe, o `404 Not Found` si no se encuentra.

### 3. Registrar un nuevo repuesto
- **Método:** `POST`
- **Ruta:** `/recursos`
- **Cabecera:** `Content-Type: application/json`
- **Cuerpo de ejemplo:**
```json
{
  "sku": "REP-005",
  "descripcion": "Bomba de agua automotriz",
  "stock": 15,
  "precio": 42.00
}
```
- **Respuestas:** `201 Created` con el registro creado, o `400 Bad Request` si el JSON está mal formado.

### 4. Actualizar un repuesto existente
- **Método:** `PUT`
- **Ruta:** `/recursos/{id}`
- **Cabecera:** `Content-Type: application/json`
- **Cuerpo de ejemplo:**
```json
{
  "sku": "REP-005",
  "descripcion": "Bomba de agua reforzada",
  "stock": 25,
  "precio": 46.50
}
```
- **Respuestas:** `200 OK` con el registro actualizado, `404 Not Found` si el ID no existe, o `400 Bad Request` si el JSON es inválido.

### 5. Eliminar un repuesto por ID
- **Método:** `DELETE`
- **Ruta:** `/recursos/{id}`
- **Respuestas:** `200 OK` tras eliminar el elemento del slice, o `404 Not Found` si el ID no existe.
