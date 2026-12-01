# go-container — descripción completa del proyecto

> Documento de referencia extendido. `README.md` es la versión corta para
> onboarding rápido; `API.md` es el contrato de endpoints. Este archivo
> describe arquitectura, decisiones de diseño y el porqué de cada pieza,
> con el máximo detalle posible al día de hoy.

---

## 1. Qué es

Un panel de administración de Docker self-hosted, tipo Portainer simplificado:
gestión de containers, imágenes, redes, volúmenes, "stacks" (proyectos
docker-compose) y usuarios con roles, todo desde un navegador. El backend
es un proxy autenticado sobre el Docker Engine API del host (vía
`/var/run/docker.sock`), no una reimplementación de Docker.

Se distribuye como **un solo binario Go que embebe el build de producción
del frontend** (`static/embedded`), así que en producción es un único
contenedor sirviendo tanto la API como la SPA.

---

## 2. Stack tecnológico

| Capa | Tecnología |
|---|---|
| Backend | Go 1.26, [Gin](https://gin-gonic.com/) v1.10 (router/HTTP), [GORM](https://gorm.io/) + `gorm.io/driver/postgres` (ORM), PostgreSQL 16, `golang-jwt/jwt/v5` (auth), `gorilla/websocket` (shell y logs en vivo), `golang.org/x/crypto/bcrypt` (hash de passwords) |
| Frontend | Vue 3.5 (Composition API + `<script setup>`), Vite 8, Pinia 4 (store de auth), Vue Router 5, Headless UI (`@headlessui/vue`) para combos/diálogos accesibles, `@xterm/xterm` + `@xterm/addon-fit` (terminal en el browser), Axios |
| Infra | Docker & Docker Compose (dev), imagen multi-stage única para prod (`Dockerfile.prod`), `docker-cli` + `docker-cli-compose` instalados dentro de la imagen runtime porque el backend invoca el CLI real de `docker compose` para los stacks |

No hay frameworks de CSS (Tailwind, Bootstrap): `front/src/style.css` es CSS plano con variables de tema (claro/oscuro vía `useTheme`).

---

## 3. Estructura del repo

```
go-container/
├── app/                        # Backend Go
│   ├── main.go                 # Entry point: conecta DB/Docker, arranca watcher, router, crash recovery
│   ├── api/                    # Handlers HTTP + registro de rutas (uno por dominio)
│   │   ├── router.go           # RegisterRoutes: orquesta todos los grupos + fallback estático
│   │   ├── health.go           # GET /health
│   │   ├── auth.go             # /auth/register, /auth/login
│   │   ├── users.go            # /users (CRUD + deactivate)
│   │   ├── docker.go           # /docker/* (containers, images, networks, volumes)
│   │   ├── stacks.go           # /stacks/* (compose projects)
│   │   ├── logs.go             # /logs (histórico persistido)
│   │   └── cors.go             # Middleware CORS (origen configurable)
│   ├── auth/
│   │   ├── jwt.go              # Generación de JWT (claims: username, role, exp 24h)
│   │   └── middleware.go       # RequireAuth (valida token + is_active contra DB), RequireRole
│   ├── clients/docker.go       # Cliente HTTP crudo contra el socket de Docker (sin SDK oficial)
│   ├── ws/docker.go            # Handlers WebSocket: shell interactiva y logs streaming
│   ├── stacks/stack.go         # Lógica de docker-compose CLI (deploy/stop/pull/force-deploy/remove)
│   ├── watcher/container.go    # Goroutine: escucha eventos "die" de Docker, persiste logs
│   ├── logging/crash.go        # Tee de logs a archivo + recuperación de crash al reiniciar
│   ├── static/static.go        # Sirve el SPA embebido (embed.FS) como fallback de rutas no-API
│   ├── models/                 # User, Stack, Log (structs GORM + queries propias, sin repos separados)
│   ├── database/database.go    # Conexión Postgres + AutoMigrate
│   ├── config/config.go        # Todas las env vars con default, en un solo lugar
│   ├── utils/                  # admin.go (auto-provisioning), pagination.go, random.go, request.go, response.go
│   ├── config.json              # (config runtime, ver sección 8)
│   ├── logs/crash.log           # Archivo de crash log (generado en runtime, no versionado en la práctica)
│   ├── .air.toml                # Config de hot-reload para desarrollo local
│   └── Dockerfile               # Multi-stage: dev (air) / build / runtime
├── front/                      # Frontend Vue 3
│   ├── src/
│   │   ├── main.js, App.vue
│   │   ├── router/index.js     # Rutas + guard global (auth + adminOnly)
│   │   ├── stores/auth.js      # Pinia store, persiste token+user en localStorage
│   │   ├── api/                # client.js (axios instance + interceptors) + wrappers por dominio
│   │   ├── components/         # AppNav, AppIcon, AppSelect, ConfirmDialog, LogsViewer, ShellTerminal, ViewHeader
│   │   ├── composables/        # useTheme (claro/oscuro), useConfirm (diálogo de confirmación programático)
│   │   ├── utils/               # badge.js (colores de status), format.js
│   │   └── views/               # Login, Register, Users, Dashboard, Containers(+Detail), Stacks(+Detail), Images, Networks, Volumes, About, NotFound
│   └── Dockerfile               # dev (vite) / build (assets estáticos)
├── docs/                        # Landing page estática (index.html + logo.svg) — no es la app, es material de presentación
├── docker-compose.yml           # Orquesta app+db+front para desarrollo (hot reload en ambos)
├── Dockerfile.prod              # Build de un solo contenedor: compila front, lo embebe en el binario Go
├── API.md                       # Contrato completo de la API (fuente de verdad de endpoints)
├── README.md                    # Onboarding corto
└── .dockerignore / .gitignore
```

---

## 4. Backend — arquitectura y decisiones

### 4.1 Arranque (`main.go`)

Orden estricto en `main()`:

1. `database.Connect()` — conecta a Postgres y corre `AutoMigrate` sobre `User`, `Log`, `Stack`.
2. `logging.RecoverPreviousCrash(db)` — si quedó contenido en el crash log de una corrida anterior que no cerró limpio, se guarda como `Log{source: "system"}` y se limpia el archivo. Debe correr **antes** de abrir el archivo para esta corrida.
3. `logging.OpenCrashLog()` — abre el archivo en modo append; el logger estándar de Go y el logger de Gin (`gin.DefaultWriter`/`gin.DefaultErrorWriter`) se redirigen con `io.MultiWriter(stdout, crashFile)`, así todo lo que se loguea (incluido lo que imprime `gin.Recovery()` ante un panic en un handler) queda también en disco.
4. `defer recover()` a nivel de `main` — si algo panickea fuera del contexto de un handler HTTP, igual se loguea el stack trace antes de salir con `os.Exit(1)`.
5. `clients.DockerConnect()` — valida conectividad al socket de Docker.
6. `utils.EnsureAdminUser()` — crea un admin random si no existe ninguno.
7. Lanza `watcher.WatchContainerDeaths` en una goroutine con su propio `context.Context` cancelable.
8. Levanta el router Gin en `:9000` en una goroutine separada (si `router.Run` devuelve error, es fatal).
9. Bloquea esperando `SIGINT`/`SIGTERM`; al recibir la señal, cancela el watcher y llama `logging.ClearCrashLog()` — es decir, **un shutdown limpio borra el crash log**, porque su sola existencia al reiniciar es la señal de "la corrida anterior no terminó bien".

### 4.2 Autenticación y autorización

- JWT (`HS256`, secreto = `SECRET_KEY`) con claims `username` + `role`, expira a las 24hs.
- **El rol del token no es de fiar por sí solo**: `RequireAuth` siempre revalida contra la fila real del usuario en la DB en cada request, y rechaza si `is_active=false`. Esto significa que desactivar un usuario invalida su sesión de forma inmediata sin necesidad de revocar/blacklistear tokens.
- Los WebSockets (shell, logs live) no pueden mandar el header `Authorization` desde un browser nativo, así que `RequireAuth` acepta el JWT también como query param `?token=`, como fallback general (no exclusivo de WS).
- `RequireRole(roles...)` es un middleware Gin genérico que compara el rol seteado en contexto contra una lista de roles permitidos.

### 4.3 Dominios de la API (ver `API.md` para el contrato exacto)

- **health** — liveness check sin dependencias (no toca la DB).
- **auth** — registro público (siempre `viewer`) y login (por `username` o `email`).
- **users** — CRUD con reglas de "self or admin"; borrar la propia cuenta desactiva en vez de eliminar, borrar la de otro (siendo admin) sí es hard delete.
- **docker** — proxy sobre containers/imágenes/redes/volúmenes. Los endpoints de item único devuelven el JSON crudo de Docker tal cual (sin transformar); los listados sí se transforman a un envelope paginado propio porque Docker no pagina nativamente ninguno de sus listados.
- **stacks** — a diferencia del resto, **no es pass-through**: expone un modelo propio (`Stack`) persistido en Postgres, y cada operación (`deploy/stop/pull/force-deploy/remove`) invoca el binario real `docker compose` vía `os/exec` contra el mismo socket.
- **logs** — histórico de solo lectura, alimentado exclusivamente por el watcher de containers y por la recuperación de crash del propio proceso; no hay endpoint de escritura manual.

### 4.4 Cliente Docker (`clients/docker.go`)

No usa el SDK oficial `docker/docker/client` — es un cliente HTTP hecho a mano que habla contra el socket Unix (`DOCKER_SOCKET_PATH`) usando la Engine API REST directamente. Esto explica por qué los endpoints de item único devuelven el JSON de Docker sin tocar: son forwards casi literales de la respuesta del daemon.

### 4.5 Shell interactiva y logs en vivo (`ws/docker.go`)

- **Shell** (`GET /docker/containers/:id/shell`): abre un WebSocket, crea un `exec` dentro del contenedor vía la Engine API (`cmd` configurable, default `/bin/sh`), y a partir de ahí multiplexa stdin/stdout+stderr crudos (modo tty de Docker) directo por el socket. El primer mensaje es de control (`{"type":"ready","exec_id":...}`) para que el cliente pueda después pedir un resize (`POST /docker/exec/:execId/resize`) — que es un endpoint HTTP normal, separado del WS.
- **Logs live** (`GET /docker/containers/:id/logs/live`): solo lectura, arranca con las últimas `tail` líneas y sigue el stream de Docker; si el contenedor no es tty, desmultiplexa el framing propio de Docker antes de mandar cada línea como frame de texto.
- Cerrar el WebSocket del lado del cliente mata la sesión de `exec` del lado de Docker (no queda huérfana).

### 4.6 Stacks (`stacks/stack.go`)

Réplica simplificada de "Stacks" de Portainer:

- El contenido de `compose`/`env_vars` en la fila `Stack` de Postgres **es la fuente de verdad** — antes de cada operación se reescriben a `STACKS_DIR/<name>/docker-compose.yml` y `.env` en disco, porque el filesystem del contenedor de go-container no está garantizado que persista entre reinicios/redeploys.
- Cada operación corre uno o más pasos de `docker compose` vía `os/exec.CommandContext`, seteando `DOCKER_HOST=unix://<socket>` en el entorno del subproceso, y con `-p <name>` para namespacear el proyecto.
- `LastOutput` acumula el stdout+stderr combinado de cada paso ejecutado hasta el que falla; si un paso falla, el resto no corre y el stack queda en `status: "error"` con `LastError` seteado — pero **queda persistido igual**, para poder corregir el compose y reintentar con `PUT` sin perder el registro.
- Operaciones: `Deploy` (`up -d --remove-orphans`), `Stop` (`stop`, no borra nada), `Pull` (`pull` + `up -d`), `ForceDeploy` (`down --rmi all` → `build --no-cache --pull` → `up -d --force-recreate`, para cuando un build quedó pegado en una layer vieja), `Remove` (`down [-v]` + borra la fila y los archivos en disco).
- Validación de nombre estricta (`^[a-z0-9][a-z0-9_-]{0,63}$`) porque el nombre se usa tanto como project name de compose como componente de un path de filesystem — no es solo cosmético, es una barrera contra path traversal.

### 4.7 Watcher de muertes de containers (`watcher/container.go`)

Goroutine de vida completa del proceso que escucha el feed de eventos de Docker (`/events`, filtrado a `die`) y por cada evento:

1. Pide las últimas 500 líneas de log del contenedor recién muerto.
2. Las persiste como `Log{source: "container", exit_code, container_id, container_name}`.

Se reconecta solo ante errores del stream (reinicio del daemon, hipo del socket) con un delay fijo de 2s, en vez de morir. Esto es lo que permite ver por qué murió un contenedor aunque después alguien lo borre o el log driver rote sus logs — Docker por sí solo no garantiza esa persistencia.

### 4.8 Recuperación de crash (`logging/crash.go`)

Problema que resuelve: un proceso que panickea fuera de un handler HTTP, o que recibe un `SIGKILL`/OOM-kill del kernel, no tiene chance de escribir nada a Postgres sobre su propia muerte. Solución:

- El logger estándar se tee a un archivo local (`CRASH_LOG_PATH`) además de stdout.
- Un shutdown limpio (`SIGINT`/`SIGTERM` capturado en `main`) trunca ese archivo.
- Si al arrancar el archivo **no** está vacío, significa que la corrida anterior no pasó por el shutdown limpio — su contenido se guarda como `Log{source: "system"}` y se limpia.
- Límite reconocido explícitamente en el código: un `SIGKILL` no le da tiempo al proceso ni siquiera a que el `MultiWriter` complete la escritura a disco en el peor caso — no es 100% infalible, pero cubre panics y `SIGTERM` (el caso común de un `docker stop`/redeploy).

### 4.9 Estático embebido (`static/static.go`)

Usa `//go:embed all:embedded` para compilar el build de Vite dentro del binario. En dev, esa carpeta solo tiene un placeholder (Vite sirve la app real en `:5173`); `Dockerfile.prod` sobreescribe `static/embedded` con el output real de `vite build` **antes** de compilar el binario Go. El `NoRoute` handler intenta servir el archivo pedido desde el FS embebido y si no existe cae a `index.html` (comportamiento típico de SPA con client-side routing).

### 4.10 Auto-provisioning de admin (`utils/admin.go`)

Al arrancar, si no existe ningún usuario con rol `administrator`, se genera uno con username/password aleatorios (`RandomString`) y se imprimen por stdout (y por lo tanto también al crash log, vía el `MultiWriter`). No hay endpoint para recuperar esas credenciales después — quedan solo en el log de arranque del container.

### 4.11 Modelos (GORM, sin capa de repositorio separada)

- **User** — username/email únicos, password con `json:"-"` (nunca se serializa), hash bcrypt, rol validado con `Role.Valid()`.
- **Stack** — nombre único, `compose`/`env_vars` como `text`, `status` enum (`running|stopped|error`), `last_output`/`last_error` con `omitempty`.
- **Log** — `source` enum (`container|system`), campos de container opcionales (`omitempty`), `exit_code` como puntero (`*int`) para poder distinguir "no aplica" de "salió con código 0".

Los modelos tienen sus propios métodos de persistencia (`Create`, `Update`, `Delete`, `FindXByY`, `ListX`) en vez de un patrón repository/DAO separado — es deliberadamente plano.

---

## 5. Frontend — arquitectura y decisiones

### 5.1 Ruteo y guards (`router/index.js`)

Guard global único (`router.beforeEach`):
- Si la ruta no es `meta.public` y no hay sesión (`auth.isAuthenticated`) → redirige a `login`.
- Si la ruta es `meta.adminOnly` y el usuario no es `administrator` → redirige a `users` (la única vista no admin-only además de login/register/about).

Rutas: `login`, `register` (públicas) · `users` (`/`, default para cualquier autenticado) · `dashboard`, `containers` (+`:id` detalle), `stacks` (+`:name` detalle, con `/stacks/new` reusando la misma vista de detalle en modo creación), `images`, `networks`, `volumes` (todas `adminOnly`) · `about` (pública para cualquier autenticado) · `not-found` (catch-all `:pathMatch(.*)*`).

### 5.2 Estado de auth (`stores/auth.js`)

Store Pinia minimalista, sin plugin de persistencia externo: persiste manualmente `{token, user}` en `localStorage` bajo la key `go-container-auth`, con `try/catch` al leer (si el JSON está corrupto, arranca en estado deslogueado en vez de romper). Getters: `isAuthenticated`, `role`, `isAdministrator`.

### 5.3 Capa de API (`src/api/`)

- `client.js` — instancia de Axios centralizada (headers, interceptor de auth/errores).
- `auth.js`, `users.js`, `docker.js`, `stacks.js` — wrappers delgados por dominio, uno por grupo de endpoints del backend.

### 5.4 Componentes reutilizables

- **AppNav** — navegación principal, probablemente condicionada por rol (oculta secciones admin-only para `viewer`/`editor`, aunque el enforcement real es del backend).
- **AppIcon** — set de íconos SVG inline.
- **AppSelect** — combo custom (sobre Headless UI) para reemplazar el `<select>` nativo con estilos propios.
- **ConfirmDialog** + **useConfirm** — diálogo de confirmación programático (promesa) en vez de `window.confirm`, para acciones destructivas (borrar container, eliminar stack, etc.).
- **LogsViewer** — consume el WebSocket de logs en vivo (`/docker/containers/:id/logs/live`) y pinta el stream.
- **ShellTerminal** — envuelve `@xterm/xterm` + `@xterm/addon-fit`, conecta al WebSocket de shell interactiva, maneja el mensaje inicial de control (`exec_id`) y el resize.
- **ViewHeader** — header genérico de página (título + acciones), reusado por las vistas de listado para no repetir markup.
- **useTheme** — toggle claro/oscuro persistido (coherente con las variables de tema definidas en `style.css` y en `docs/index.html`).

### 5.5 Vistas

| Vista | Rol requerido | Qué hace |
|---|---|---|
| `LoginView` / `RegisterView` | pública | Auth inicial; registro siempre crea `viewer`. |
| `UsersView` | cualquier autenticado | Lista usuarios (paginada); gestión completa (crear/editar rol/desactivar/borrar) solo visible/habilitada para admin. |
| `DashboardView` | admin | Vista resumen (probablemente conteo/estado de containers, stacks, etc. — pantalla más nueva del proyecto). |
| `ContainersView` / `ContainerDetailView` | admin | Listado con estado y acciones (start/stop/restart/delete); detalle con stats en vivo, logs, shell interactiva embebida. |
| `StacksView` / `StackDetailView` | admin | Listado de stacks; detalle es tanto editor de `docker-compose.yml`/`.env` como panel de acciones (deploy/stop/pull/force-deploy/delete), reusado también para `/stacks/new`. |
| `ImagesView` | admin | Listado + borrado. |
| `NetworksView` | admin | Listado + crear/borrar (con el caso especial de `force` que desconecta containers antes de borrar). |
| `VolumesView` | admin | Listado + crear/borrar. |
| `AboutView` | cualquier autenticado | Info del proyecto. |
| `NotFoundView` | — | Catch-all de rutas no reconocidas. |

### 5.6 Utilidades

- `utils/badge.js` — mapea estados (`running`, `exited`, `error`, etc.) a estilos de badge consistentes en toda la UI.
- `utils/format.js` — formateo (bytes, fechas, duraciones) para las tablas de listados.

---

## 6. Infraestructura y despliegue

### 6.1 Desarrollo (`docker-compose.yml`)

Tres servicios con hot-reload en ambos lados:

- `app` — build con `target: dev` del `Dockerfile` del backend (usa [Air](https://github.com/air-verse/air) para recompilar Go al vuelo), monta el código fuente como volumen, monta `/var/run/docker.sock` del host, expone `9000`.
- `db` — Postgres 16 alpine, expuesto en `5433` del host (para no chocar con un Postgres local en `5432`), volumen nombrado `pgdata`.
- `front` — build con `target: dev` del `Dockerfile` del frontend (Vite dev server), monta el código fuente, expone `5173`.

### 6.2 Producción (`Dockerfile.prod`)

Un único build multi-stage que termina en **un solo contenedor**:

1. `front-build` (node:22-alpine) — `npm install` + `npm run build` del frontend.
2. `back-build` (golang:1.26.5-alpine3.24) — compila el backend con `CGO_ENABLED=0`, pero antes copia el output del stage anterior a `./static/embedded/`, así el `go:embed` lo empaqueta dentro del binario.
3. Runtime (`alpine:3.24`) — solo el binario compilado + `dmidecode` + `docker-cli` + `docker-cli-compose` (necesarios: `dmidecode` para lo que sea que use `clients/docker.go` o alguna verificación de host, `docker-cli`/`docker-cli-compose` porque `stacks/stack.go` invoca el CLI real, no la API, para las operaciones de compose).

Build: `docker build -f Dockerfile.prod -t go-container:prod .`

Este contenedor de producción necesita, igual que en dev, acceso a `/var/run/docker.sock` del host (montado como volumen al correrlo) para poder operar sobre Docker.

### 6.3 Variables de entorno

| Variable | Default | Uso |
|---|---|---|
| `SECRET_KEY` | `default_secret_key` | Firma de JWT — **cambiar en producción**, si no cualquiera puede forjar tokens. |
| `DB_HOST` / `DB_PORT` / `DB_USER` / `DB_PASSWORD` / `DB_NAME` | `localhost` / `5432` / `postgres` / `postgres` / `go_container` | Conexión Postgres. |
| `DOCKER_SOCKET_PATH` | `/var/run/docker.sock` | Socket del Docker Engine a proxear. |
| `CORS_ALLOWED_ORIGIN` | `http://localhost:5173` | Único origen permitido por el middleware CORS. |
| `CRASH_LOG_PATH` | `logs/crash.log` | Archivo local donde se tee-ea el log para sobrevivir un crash. |
| `STACKS_DIR` | `stacks` | Directorio donde se materializan los `docker-compose.yml`/`.env` de cada stack antes de correr el CLI. |

Todas centralizadas en `app/config/config.go`, ninguna se lee directamente con `os.Getenv` en otro lado del código.

---

## 7. Modelo de roles y seguridad

- Tres roles: `viewer` (default de auto-registro), `editor` (mismo alcance que viewer hoy — reservado para permisos de escritura futuros, no implementado todavía), `administrator` (acceso total).
- Todo lo de `/users` y `/docker` y `/stacks` y `/logs` requiere `administrator`, salvo `GET /users` que cualquier autenticado puede ver.
- El enforcement real es 100% server-side (`RequireRole` en cada grupo de rutas); el frontend oculta secciones según rol solo por UX, no como control de acceso — así que el modelo de amenaza asume que el backend es la única barrera real.
- Password nunca se serializa (`json:"-"` a nivel de struct, no un filtro manual en cada handler).
- Revalidación de `is_active` contra la DB en cada request (no solo al emitir el token) — un admin puede desactivar a alguien y el efecto es inmediato, sin necesidad de infraestructura de revocación de JWT.

---

## 8. Piezas menos obvias / notas para quien retome el proyecto

- **`app/config.json`** existe en el repo raíz de `app/` — vale la pena confirmar si sigue en uso o es remanente de una config anterior a la migración a variables de entorno (`config/config.go` no lo lee).
- **`docs/`** es una landing page estática de presentación (HTML+CSS inline, sin build step), no forma parte de la app ni se sirve desde el backend — es material aparte, probablemente para GitHub Pages o similar.
- Hay una carpeta hermana **`Simple Deploy Hub/`** en el mismo directorio de trabajo: un proyecto Vite/React/TanStack Router generado con Lovable (`.lovable/project.json`, `AGENTS.md`) que parece un prototipo/mockup de UI para el mismo dominio (rutas `containers`, `images`, `networks`, `stacks`, `users`, `about`) con datos mockeados (`mock-data.ts`). No está integrado con el backend Go — conviene aclarar con el autor si es material de referencia de diseño o un experimento descartable antes de tocarlo.
- La feature de **stacks** es la más nueva y la más compleja operativamente: depende de que el contenedor de go-container tenga el CLI `docker compose` instalado y el socket montado, no solo la API HTTP de Docker como el resto.
- El **watcher** y el **crash logging** son las dos piezas que existen específicamente para compensar limitaciones de Docker/el propio proceso reteniendo información después de que algo muere — no son features de producto, son infraestructura de observabilidad interna.
- No hay tests automatizados visibles en el repo (ni `_test.go` ni specs de frontend) al momento de este documento.
