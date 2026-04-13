# 🪐 Júpiter - API Gateway (Golang)

Orquestador central de tráfico, autenticación y comunicación asíncrona con Workers.

## Stack Técnico

- **Lenguaje:** Go 1.21+
- **Framework Web:** Gin / Fiber
- **ORM:** GORM (PostgreSQL)
- **WebSockets:** Gorilla WebSocket
- **Colas:** RabbitMQ

## Guía de Inicio

1. **Resolver dependencias:**
   ```bash
   go mod tidy
   ```

2. **Correr servidor en desarrollo:**
   ```bash
   go run cmd/api/main.go
   ```

## Especificaciones del Sistema

Por defecto, la API se despliega y expone sus servicios REST y WebSockets en el puerto: **8080**

## Reglas de Git y Flujo de Trabajo

Todo el equipo se acoge a las directrices delineadas en el archivo principal de `skill-git.md`. Puntualmente para el desarrollo, tener en consideración que las tareas de Gateway deben desarrollarse en ramas `feature/`.
* **Nota importante para el equipo:** Solo **Juanes (Estka)** tiene el permiso de Code Review y para probar/mergear hacia la rama productiva `main`.

# 🚀 Configuración e Instalación - GORM + PostgreSQL

## 📦 Requisitos

* Go 1.22+
* PostgreSQL instalado

---

## 🐘 Instalación de PostgreSQL (Ubuntu)

```bash
sudo apt update
sudo apt install postgresql postgresql-contrib -y
```

### Iniciar servicio

```bash
sudo service postgresql start
```

### Acceder a PostgreSQL

```bash
sudo -u postgres psql
```

### Configurar extensión UUID

```sql
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
```

### Configurar contraseña del usuario postgres

```sql
ALTER USER postgres WITH PASSWORD 'postgres';
```

Salir:

```sql
\q
```

---

## 📁 Inicializar proyecto Go

```bash
go mod init github.com/Jeskaai/jupiter-api-gateway
```

---

## 📦 Instalación de dependencias

```bash
go get gorm.io/gorm
go get gorm.io/driver/postgres
go get github.com/google/uuid
go mod tidy
```

---

## 🗂️ Estructura del proyecto

```
jupiter-api-gateway/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   └── database/
│       └── db.go
│
├── pkg/
│   └── models/
│       └── user.go
│
├── go.mod

## ▶️ Ejecutar el proyecto

Desde la raíz del proyecto:

```bash
go run cmd/api/main.go
```

---

## ✅ Resultado esperado

```bash
Conectado a PostgreSQL correctamente
```

---

## 🧪 Verificar tabla en PostgreSQL

```bash
sudo -u postgres psql
```

```sql
\c postgres
\dt
```

Deberías ver:

```
users
```

---

## 🎯 Objetivo cumplido

* Conexión a PostgreSQL con GORM ✅
* Modelo `User` definido correctamente ✅
* Auto-Migración implementada ✅
* Tabla creada automáticamente ✅

---



# 🚀 Jupiter API Gateway - Auth Module

## 📌 Descripción

Este módulo implementa autenticación de usuarios usando:

* Registro de usuarios
* Login
* Generación de JWT
* Middleware de protección de rutas

---

## 🛠️ Tecnologías

* Go (Golang)
* Gin Gonic
* GORM
* PostgreSQL
* JWT (golang-jwt)
* bcrypt

---

## ⚙️ Variables de entorno

Crear un archivo `.env`:

```
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=postgres
DB_PORT=5432
JWT_SECRET=supersecretkey
```

---

## 🔐 Endpoints

### 📍 Registro

```
POST /api/v1/auth/register
```

Body:

```json
{
  "email": "test@test.com",
  "password": "123456"
}
```

---

### 📍 Login

```
POST /api/v1/auth/login
```

Body:

```json
{
  "email": "test@test.com",
  "password": "123456"
}
```

Respuesta:

```json
{
  "token": "JWT_TOKEN"
}
```

---

## 🔒 Rutas protegidas

### 📍 Perfil

```
GET /api/v1/profile
```

Headers:

```
Authorization: Bearer TU_TOKEN
```

---

## 🧠 Arquitectura

Se implementó inyección de dependencias:

* `database` → conexión a DB
* `handlers` → lógica HTTP
* `middleware` → validación JWT

✔ Sin variables globales
✔ Código desacoplado
✔ Escalable

---

## 🔐 Seguridad implementada

* Hash de contraseñas con bcrypt
* JWT con expiración
* Validación de firma
* Validación de método de firma (HMAC)
* Uso de `JWT_SECRET` desde variables de entorno

---

## ▶️ Cómo ejecutar

```bash
go run cmd/api/main.go
```

Servidor:

```
http://localhost:8080
```

---

## 🌿 Git

Rama de desarrollo:

```
feature/sprint2-auth-endpoints
```

---

## ✅ Estado

✔ Registro implementado
✔ Login implementado
✔ JWT funcional
✔ Middleware de protección activo

---

## 🚀 Próximas mejoras

* Refresh tokens
* Roles (RBAC)
* Service layer
* Validaciones avanzadas
* Logging estructurado
