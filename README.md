# URL Shortener (Go + MongoDB)

Servicio de acortamiento de URLs desarrollado en **Go** con **Gin**, **MongoDB**, interfaz web integrada y documentación interactiva **Swagger (OpenAPI)**.

Transforma cualquier enlace largo en un código corto único mediante un contador atómico en MongoDB codificado en **Base62** (ej: `/q0V`), con seguimiento de clics en tiempo real y opción de generar el código QR del enlace acortado.

---

## Características principales

* **Codificación Base62 sin colisiones:** Cada enlace obtiene un ID secuencial atómico en MongoDB (`FindOneAndUpdate` + `$inc`) convertido a Base62 (`0-9`, `a-z`, `A-Z`), logrando máxima brevedad y miles de millones de combinaciones únicas.
* **Código QR opcional para cada enlace corto:** Permite visualizar y descargar en formato PNG el código QR del enlace generado (`/api/v1/qr/:code`).
* **Métricas en tiempo real:** Cada redirección incrementa atómicamente el contador de `clicks` del enlace en MongoDB (consultable en `/api/v1/stats/:code`).
* **Frontend Web integrado (`//go:embed`):** Interfaz moderna servida directamente en `/` con copia en un clic, modal de código QR e historial de enlaces recientes con clics en vivo.
* **Listo para producción (Render):** Detección automática del dominio público HTTPS (`X-Forwarded-Proto`), endpoint `/health` y configuración `render.yaml`.
* **Documentación interactiva:** Interfaz Swagger UI integrada en `/swagger/index.html`.
* **Arquitectura limpia:** Separación en capas (`cmd`, `handler`, `repository`, `models`, `shortener`, `web`) desacoplada mediante interfaces para testing unitario.

---

## Tecnologías utilizadas

* **Lenguaje:** Go 1.24+
* **Framework HTTP:** [Gin](https://github.com/gin-gonic/gin)
* **Base de datos:** MongoDB / MongoDB Atlas (`go.mongodb.org/mongo-driver`)
* **Generación QR:** [`skip2/go-qrcode`](https://github.com/skip2/go-qrcode)
* **Documentación API:** Swaggo (`swaggo/swag` + `gin-swagger`)
* **Frontend:** HTML5 + CSS3 + JavaScript Vanilla embebido en el binario Go

---

## Estructura del proyecto

```text
url-shortener/
├── cmd/
│   └── api/
│       ├── main.go            # Punto de entrada, carga de .env, conexión a DB y rutas
│       └── router_test.go     # Tests de integración de rutas, frontend, QR y métricas
├── docs/                      # Especificación OpenAPI autogenerada por swag
├── internal/
│   ├── handler/
│   │   └── url_handler.go     # Controladores HTTP (shorten, redirect, qr y stats)
│   ├── models/
│   │   └── url.go             # Modelos de dominio (MongoDB) y DTOs JSON
│   ├── repository/
│   │   └── mongo_repo.go      # Persistencia en MongoDB, índices y contador atómico
│   └── shortener/
│       ├── base62.go          # Codificador de enteros únicos a Base62
│       └── base62_test.go     # Tests unitarios de Base62
├── web/                       # Frontend HTML/CSS/JS embebido en el binario Go
│   ├── embed.go
│   ├── index.html
│   ├── styles.css
│   └── app.js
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

Creá un archivo `.env` en la raíz del proyecto con tu cadena de conexión de **MongoDB Atlas** (o `mongodb://localhost:27017` si preferís usar Docker en local):

```env
MONGO_URI=mongodb+srv://<usuario>:<password>@<cluster>.mongodb.net/?retryWrites=true&w=majority
MONGO_DB=url_shortener
PORT=8080
```

> **Alternativa con Docker local:** Si no usás MongoDB Atlas, podés levantar una instancia local ejecutando `docker compose up -d`.

### 3. Ejecutar el servidor

```bash
go run ./cmd/api
```

* **Aplicación web:** `http://localhost:8080`
* **Swagger UI:** `http://localhost:8080/swagger/index.html`

---

## Endpoints de la API

| Método | Ruta | Descripción |
| :--- | :--- | :--- |
| `GET` | `/` | Interfaz web del acortador |
| `POST` | `/api/v1/shorten` | Recibe `{"original_url": "..."}` y devuelve el enlace corto Base62 |
| `GET` | `/:code` | Suma `+1` a los clics y redirige (`307`) a la URL original |
| `GET` | `/api/v1/qr/:code` | Genera la imagen PNG del código QR del enlace corto (`?download=1` descarga) |
| `GET` | `/api/v1/stats/:code` | Devuelve la URL original, fecha de creación y total de clics |
| `GET` | `/health` | Healthcheck del servicio |

### Ejemplo de uso (`POST /api/v1/shorten`)

**Request:**
```json
{
  "original_url": "https://www.ejemplo.com/articulo/direccion-muy-larga"
}
```

**Response (`201 Created`):**
```json
{
  "code": "q0V",
  "short_url": "http://localhost:8080/q0V",
  "original_url": "https://www.ejemplo.com/articulo/direccion-muy-larga"
}
```

---

## Tests y desarrollo

Ejecutar toda la suite de tests:
```bash
go test -v ./...
```

Regenerar la documentación Swagger:
```bash
swag init -g cmd/api/main.go
```
