# URL Shortener API (Go + MongoDB)

Servicio REST de acortamiento de URLs desarrollado en **Go** con **Gin**, **MongoDB** y documentación interactiva **Swagger (OpenAPI)**.

Permite transformar enlaces largos en URLs cortas legibles y libres de colisiones, ya sea detectando automáticamente el tema de la página combinándolo con un ID único en **Base62** (ej: `/macetas-q0V`), o definiendo un **alias personalizado** elegido por el usuario (ej: `/mis-macetas`).

---

## Características principales

* **Slugs inteligentes automáticos (`O(1)` sin latencia de red):** Analiza la estructura de la URL original para extraer una palabra clave representativa y la combina con un ID secuencial atómico codificado en Base62 (ej: `https://vivero.com/tienda/macetas-de-ceramica` -> `http://localhost:8080/macetas-q0V`).
* **Alias personalizados (`custom_alias`):** Permite elegir el nombre exacto del enlace corto, normalizando tildes/espacios y validando duplicados o rutas reservadas.
* **Cero colisiones:** Contador atómico en MongoDB (`FindOneAndUpdate` + `$inc`) e índice único sobre el campo `code`.
* **Frontend Web integrado (`//go:embed`):** Interfaz moderna servida directamente en `/` con creación rápida, copia en un clic e historial de enlaces recientes con contador de clics en vivo.
* **Métricas de uso:** Cada redirección incrementa atómicamente el contador de `clicks` del enlace en MongoDB (consultable en `/api/v1/stats/:code`).
* **Listo para la nube (Render):** Detección automática del dominio público HTTPS (`X-Forwarded-Proto`) y blueprint `render.yaml` incluido.
* **Documentación interactiva:** Interfaz Swagger UI integrada en `/swagger/index.html`.
* **Arquitectura limpia y desacoplada:** Separación en capas (`cmd`, `handler`, `repository`, `models`, `shortener`) con inyección mediante interfaces para facilitar el testing unitario.

---

## Tecnologías utilizadas

* **Lenguaje:** Go 1.24+
* **Framework HTTP:** [Gin](https://github.com/gin-gonic/gin)
* **Base de datos:** MongoDB / MongoDB Atlas (`go.mongodb.org/mongo-driver`)
* **Documentación API:** Swaggo (`swaggo/swag` + `gin-swagger`)
* **Contenedores (opcional en local):** Docker Compose

---

## Estructura del proyecto

```text
url-shortener/
├── cmd/
│   └── api/
│       ├── main.go            # Punto de entrada, carga de .env, conexión a DB y rutas
│       └── router_test.go     # Tests de integración de rutas y handlers con mock
├── docs/                      # Especificación OpenAPI autogenerada por swag
├── internal/
│   ├── handler/
│   │   └── url_handler.go     # Controladores HTTP (POST /api/v1/shorten y GET /:code)
│   ├── models/
│   │   └── url.go             # Modelos de dominio (MongoDB) y DTOs JSON
│   ├── repository/
│   │   └── mongo_repo.go      # Persistencia en MongoDB, índices y contador atómico
│   └── shortener/
│       ├── base62.go          # Codificador de enteros únicos a Base62
│       ├── slug.go            # Extractor de palabras clave y sanitizador de alias
│       └── base62_test.go     # Tests unitarios de Base62 y generación de slugs
├── web/                       # Frontend HTML/CSS/JS embebido en el binario Go
├── .gitignore                 # Exclusión de credenciales (.env) y binarios
├── docker-compose.yml         # Servicio MongoDB local opcional
├── render.yaml                # Configuración de despliegue en Render
└── go.mod
```

---

## Configuración e instalación

### 1. Clonar el repositorio

```bash
gh repo clone BertoneZ/url-shotener
cd url-shotener
```

### 2. Configurar variables de entorno

Creá un archivo `.env` en la raíz del proyecto con tu cadena de conexión de **MongoDB Atlas** (o `mongodb://localhost:27017` si usás Docker en local):

```env
MONGO_URI=mongodb+srv://<usuario>:<password>@<cluster>.mongodb.net/?retryWrites=true&w=majority
MONGO_DB=url_shortener
PORT=8080
# En producción definir el dominio público (ej: https://mi-acortador.onrender.com)
# BASE_URL=http://localhost:8080
```

> **Alternativa con Docker local:** Si no usás MongoDB Atlas, podés levantar una instancia local ejecutando `docker compose up -d`.

### 3. Ejecutar el servidor

```bash
go run ./cmd/api
```

El servidor quedará disponible en `http://localhost:8080` y la documentación interactiva en:
`http://localhost:8080/swagger/index.html`

---

## Uso de la API

### 1. Crear URL corta — Modo automático inteligente

`POST /api/v1/shorten`

**Request:**
```json
{
  "original_url": "https://vivero.com/tienda/macetas-de-ceramica"
}
```

**Response (`201 Created`):**
```json
{
  "code": "macetas-q0V",
  "short_url": "http://localhost:8080/macetas-q0V",
  "original_url": "https://vivero.com/tienda/macetas-de-ceramica"
}
```

### 2. Crear URL corta — Modo alias personalizado

`POST /api/v1/shorten`

**Request:**
```json
{
  "original_url": "https://vivero.com/catalogo",
  "custom_alias": "mis macetas"
}
```

**Response (`201 Created`):**
```json
{
  "code": "mis-macetas",
  "short_url": "http://localhost:8080/mis-macetas",
  "original_url": "https://vivero.com/catalogo"
}
```
*(Si el alias ya existe, devuelve `409 Conflict`).*

### 3. Redireccionar a la URL original

`GET /:code`

Al abrir `http://localhost:8080/mis-macetas` o `http://localhost:8080/macetas-q0V` en el navegador:
* Busca el código en MongoDB e incrementa `clicks` en `+1`.
* Responde `307 Temporary Redirect` hacia `original_url` (o `404 Not Found` si no existe).

---

## Tests y herramientas de desarrollo

Ejecutar todos los tests unitarios y de rutas:
```bash
go test -v ./...
```

Regenerar la documentación Swagger tras modificar anotaciones:
```bash
swag init -g cmd/api/main.go
```
