# URL Shortener (Go + MongoDB)

Servicio completo de acortamiento de URLs desarrollado en **Go** con **Gin**, **MongoDB**, interfaz web integrada y documentación interactiva **Swagger (OpenAPI)**.

Transforma cualquier enlace largo en un código corto único mediante un contador atómico en MongoDB codificado en **Base62** (ej: `/q0V`), garantizando cero colisiones y máxima brevedad.

---

## Características principales

* **Codificación Base62 sin colisiones:** Cada enlace obtiene un ID secuencial atómico en MongoDB (`FindOneAndUpdate` + `$inc`) convertido a Base62 (`0-9`, `a-z`, `A-Z`), permitiendo miles de millones de combinaciones en pocos caracteres.
* **Generador de códigos QR independiente y opcional:** Permite tanto generar opcionalmente el QR de un enlace acortado (`/api/v1/qr/:code`) como crear el código QR de cualquier enlace existente sin necesidad de acortarlo (`/api/v1/qr?url=...`).
* **Frontend Web integrado (`//go:embed`):** Interfaz moderna con dos pestañas (**Acortar enlace** y **Generar QR**), copia en un clic, descarga de PNG e historial con clics en vivo.
* **Métricas en tiempo real:** Cada redirección incrementa atómicamente el contador de `clicks` del enlace en MongoDB (consultable en `/api/v1/stats/:code`).
* **Listo para la nube (Render):** Detección automática del dominio público HTTPS (`X-Forwarded-Proto`) y blueprint `render.yaml` incluido.
* **Documentación interactiva:** Interfaz Swagger UI integrada en `/swagger/index.html`.
* **Arquitectura limpia:** Separación en capas (`cmd`, `handler`, `repository`, `models`, `shortener`, `web`) desacoplada por interfaces.

---

## Tecnologías utilizadas

* **Lenguaje:** Go 1.24+
* **Framework HTTP:** [Gin](https://github.com/gin-gonic/gin)
* **Base de datos:** MongoDB / MongoDB Atlas (`go.mongodb.org/mongo-driver`)
* **Documentación API:** Swaggo (`swaggo/swag` + `gin-swagger`)
* **Frontend:** HTML5 + CSS3 + JavaScript Vanilla embebido en el binario Go

---

## Estructura del proyecto

```text
url-shortener/
├── cmd/
│   └── api/
│       ├── main.go            # Punto de entrada, carga de .env, conexión a DB y rutas
│       └── router_test.go     # Tests de integración de rutas, frontend y handlers
├── docs/                      # Especificación OpenAPI autogenerada por swag
├── internal/
│   ├── handler/
│   │   └── url_handler.go     # Controladores HTTP (shorten, redirect y stats)
│   ├── models/
│   │   └── url.go             # Modelos de dominio (MongoDB) y DTOs JSON
│   ├── repository/
│   │   └── mongo_repo.go      # Persistencia en MongoDB, índices y contador atómico
│   └── shortener/
│       ├── base62.go          # Codificador de enteros únicos a Base62
│       └── base62_test.go     # Tests unitarios de Base62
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
```

> **Alternativa con Docker local:** Si no usás MongoDB Atlas, podés levantar una instancia local ejecutando `docker compose up -d`.

### 3. Ejecutar el servidor

```bash
go run ./cmd/api
```

* **Aplicación web:** `http://localhost:8080`
* **Swagger UI:** `http://localhost:8080/swagger/index.html`

---

## Endpoints principales

| Método | Ruta | Descripción |
| :--- | :--- | :--- |
| `GET` | `/` | Interfaz web del acortador |
| `POST` | `/api/v1/shorten` | Recibe `{"original_url": "..."}` y devuelve el enlace corto Base62 |
| `GET` | `/:code` | Suma `+1` a los clics y redirige (`307`) a la URL original |
| `GET` | `/api/v1/qr?url=...` | Genera y devuelve el código QR (PNG) de cualquier enlace sin acortarlo |
| `GET` | `/api/v1/qr/:code` | Devuelve la imagen PNG del código QR de un enlace acortado (`?download=1` descarga) |
| `GET` | `/api/v1/stats/:code` | Devuelve URL original, fecha de creación y total de clics |
| `GET` | `/health` | Healthcheck del servicio |

---

## Tests y desarrollo

```bash
go test -v ./...
swag init -g cmd/api/main.go
```
