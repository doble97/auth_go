# Auth Go - Clean Architecture & DDD

Este proyecto es una API de Autenticación construida en **Go**, diseñada bajo los principios de **Arquitectura Hexagonal**, **Domain-Driven Design (DDD)** y **Clean Code**. El objetivo principal es mantener la lógica de negocio aislada de los detalles técnicos.

---

## 📂 Estructura de Capas

La aplicación sigue la **Regla de Dependencia**: las capas externas pueden conocer a las internas, pero el núcleo nunca conoce el exterior.

### 1. `internal/auth/domain`
Es el nivel más alto de abstracción. Aquí reside la "Verdad del Negocio".
*   **Entities:** Objetos con identidad (ej. `User`). Contienen lógica que debe cumplirse *siempre*.
*   **Value Objects:** Datos que se validan a sí mismos (ej. `Email`, `Password`). No tienen identidad propia.
*   **Interfaces:** Contratos (ej. `UserRepository`). Definen *qué* necesita el dominio sin decir *cómo* se hace.

### 2. `internal/auth/application`
Es el orquestador de la aplicación. Traduce los deseos del usuario en acciones del dominio.
*   **Use Cases:** Implementan la lógica de flujo (ej. `LoginUseCase`). Coordinan entidades y servicios.
*   **DTOs:** Objetos de transferencia de datos (`LoginInput`, `RegisterResponse`) para evitar exponer las entidades al exterior.

### 3. `internal/auth/infrastructure`
Contiene las implementaciones técnicas y herramientas externas. Es la capa que "se ensucia".
*   **HTTP Handlers:** Traductores de protocolos. Convierten JSON/HTTP en tipos de Go.
*   **Persistence:** Implementación real de repositorios (ej. `PostgresUserRepository` usando SQL puro).
*   **Security:** Adaptadores para JWT, Bcrypt y otros servicios de cifrado.

### 4. `internal/shared/platform`
Código técnico agnóstico al negocio. Es la infraestructura base reutilizable.
*   **Database:** Configuración y apertura del pool de conexiones SQL.
*   **Logger:** Configuraciones de trazabilidad y errores del sistema.

---

## 🛠️ Flujo de Ejecución (Request Flow)

Para mantener la integridad, toda petición sigue este camino estrictamente:

1.  **Transporte:** Una request llega al `infrastructure/http/handler`.
2.  **Traducción:** El handler parsea el JSON a un **DTO** y lo pasa al **UseCase**.
3.  **Orquestación:** El `application/use_case` recibe el DTO e instancia una **Entity**.
4.  **Validación:** La `domain/entity` ejecuta las reglas de negocio (ej. "mayor de 18 años").
5.  **Persistencia:** Si es válida, el UseCase llama a la interfaz del repositorio.
6.  **Ejecución:** La `infrastructure/persistence` ejecuta el SQL en la base de datos configurada en `platform`.

---

## 🚀 Principios de Diseño

*   **Dependency Injection:** Ninguna capa instancia sus dependencias; le son entregadas (inyectadas) en el constructor.
*   **Decoupling:** Podemos cambiar la base de datos o el framework HTTP sin tocar una sola línea de la lógica de negocio.
*   **Single Responsibility:** Cada archivo y paquete tiene una única razón para cambiar.

---

## 📝 Guía de Estilo
*   **Packages:** Nombres cortos, en minúsculas y en singular (`domain`, no `domains`).
*   **Visibility:** Solo exportamos (Mayúsculas) lo estrictamente necesario para la inyección de dependencias.
*   **Error Handling:** Los errores fluyen desde la infraestructura hacia arriba, pero el dominio decide qué errores son críticos para el negocio.






---

## 🏗️ Jerarquía y Dependencias

Para mantener el sistema desacoplado, seguimos una dirección de dependencia **unidireccional** hacia el núcleo (Domain).

### 📈 Mapa de Dependencias

| Capa | Conoce a / Depende de... | Responsabilidad Principal |
| :------  | :--- | :--- |
| ***Domain***   | **Nadie** | Reglas de negocio puras y definiciones (Interfaces). |
| **Application** | **Domain** | Casos de uso y orquestación del flujo de datos. |
| **Infrastructure** | **Application** y **Domain** | Implementaciones técnicas (SQL, HTTP, APIs externas). |
| **Platform** | **Nadie** | Herramientas técnicas agnósticas (DB Drivers, Loggers). |

### 🛠️ Visualización del Flujo

```mermaid
graph TD
    subgraph "Capas de Negocio"
        Infrastructure --> Application
        Application --> Domain
    end

    subgraph "Capa Técnica"
        Platform
    end

    Infrastructure -.-> Platform
    Main_Go --> Platform
    Main_Go --> Infrastructure
