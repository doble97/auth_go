# 🔐 Auth API REST - Go Backlog & Roadmap

Este documento contiene la lista de tareas (*Checklist*) y los requisitos técnicos necesarios para construir una API REST de autenticación robusta, segura y escalable utilizando **Go (Golang)** y **PostgreSQL**.

---

## 🛠️ Checklist del Proyecto

### 1. Endpoints de la API
- [ ] **`POST /api/v1/auth/register`**
  - Registro de nuevos usuarios.
  - Retorna un código `201 Created` si el proceso es exitoso.
- [ ] **`POST /api/v1/auth/login`**
  - Autenticación de usuarios existentes.
  - Retorna un token de acceso y un código `200 OK`.
- [ ] **`GET /api/v1/users/me`** *(Ruta Protegida)*
  - Retorna el perfil del usuario autenticado extrayendo su identidad a partir del token.

### 2. Seguridad y Criptografía
- [ ] **Hasheo de Contraseñas:**
  - Uso de `crypto/bcrypt` para transformar las contraseñas antes de persistirlas.
  - Configuración de un coste adecuado (`bcrypt.DefaultCost`).
- [ ] **Estrategia de Sesión (Stateless):**
  - Implementación de tokens firmados (**JWT** o **PASETO**) con tiempos de expiración cortos (ej. 15-60 minutos).
- [ ] **Middleware de Autenticación:**
  - Interceptor que valida el header `Authorization: Bearer <token>`.
  - Inyección segura de los claims del usuario (ej. `user_id`) dentro del contexto de la petición (`context.Context`).

### 3. Capa de Datos y Persistencia
- [ ] **Diseño del Esquema (Tabla `users`):**
  - `id` (UUID o serial primario).
  - `email` (VARCHAR, indexado y con restricción `UNIQUE`).
  - `password_hash` (VARCHAR).
  - `created_at` y `updated_at` (TIMESTAMPTZ).
- [ ] **Control de Versiones de BD:**
  - Gestión del esquema exclusivamente a través de herramientas de migración (`golang-migrate` con archivos `.sql`).
- [ ] **Optimización:**
  - Configuración del pool de conexiones a la base de datos (límites de conexiones abiertas e inactivas).

### 4. Validación y Respuestas HTTP
- [ ] **Validación de Datos de Entrada:**
  - Comprobación estricta de JSON entrantes (formato de email válido, requerimientos de longitud mínima en contraseñas).
- [ ] **Mecanismo de Defensa (Anti-Enumeración):**
  - Respuestas y mensajes de error genéricos en el login (*"Credenciales inválidas"*) para no revelar si un email existe o no en el sistema.
- [ ] **Semántica HTTP Correcta:**
  - `200 OK` / `201 Created` para flujos exitosos.
  - `400 Bad Request` para errores de validación de formato.
  - `401 Unauthorized` para credenciales erróneas o tokens inválidos/expirados.
  - `500 Internal Server Error` para fallos imprevistos del sistema.

### 5. Configuración y Buenas Prácticas
- [ ] **Inyección de Configuración:**
  - Lectura de credenciales sensibles (claves de bases de datos, llaves privadas de firmas de tokens) desde variables de entorno (`os.Getenv` o archivos `.env`).
- [ ] **Políticas de CORS:**
  - Configuración de los headers necesarios para permitir o restringir peticiones desde clientes web externos.
- [ ] **Estructura de Arquitectura:**
  - Desacoplamiento del código en tres capas principales mediante el uso de **interfaces**: *Handler* (HTTP), *Service/UseCase* (Negocio) y *Repository* (Datos).

### 6. Resiliencia del Servidor
- [ ] **Graceful Shutdown:**
  - Captura de señales del sistema operativo (`SIGINT`, `SIGTERM`) para apagar el servidor de manera controlada, finalizando las peticiones activas y cerrando de forma limpia las conexiones a la base de datos.

---

## 🚀 Entorno de Desarrollo Recomendado

Para agilizar el desarrollo y mantener un flujo de trabajo moderno, asegúrate de contar con:
- Un entorno basado en contenedores para levantar tu base de datos de manera aislada (ej. PostgreSQL corriendo sobre contenedores locales).
- Una herramienta de **Live-Reloading** (recarga en tiempo real) que observe los cambios de tus archivos `.go` y recompile automáticamente el binario al guardar.
- Un cliente HTTP integrado en la terminal para realizar pruebas rápidas a tus endpoints directamente desde tu entorno de edición.
