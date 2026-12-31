# Haxball Kits

Extensión de Chrome Manifest V3 para crear, guardar, compartir y aplicar configuraciones de colores de equipo de Haxball.

## Estado

El frontend permite trabajar con el servicio mock o con el adaptador HTTP; el build de la extensión agrega el origen del API configurado en el manifest. El backend Go implementa GET/POST/DELETE, usa PostgreSQL y está desplegado en `https://haxball-kits.onrender.com` con Neon Free + Render Free. El flujo listar/publicar/borrar y `/colors` fue probado manualmente en Chrome, Firefox y Haxball; el backup/restore con `pg_dump` quedó verificado (ver [`docs/BACKUP.md`](docs/BACKUP.md)). Faltan la publicación de la extensión con su ID definitivo y algunos puntos del checklist de release en [`docs/ROADMAP.md`](docs/ROADMAP.md).

## Estructura

- `frontend/`: React, TypeScript, Vite, extensión Chrome y pruebas Vitest.
- `backend/`: dominio, handlers HTTP y repositorios en memoria y PostgreSQL.
- `frontend/docs/SPEC.md`: alcance y criterios funcionales/visuales del cliente.
- `docs/API.md`: contrato objetivo compartido entre frontend y backend.
- `docs/BACKUP.md`: procedimiento de backup y recuperación de PostgreSQL.
- `docs/PRIVACY.md`: política de privacidad de la extensión.
- `docs/ROADMAP.md`: plan de chunks y decisiones pendientes hasta producción.

## Requisitos

- Node.js y npm compatibles con la versión del lockfile.
- Go `1.27` según `backend/go.mod`.

## Desarrollo del frontend

```sh
cd frontend
npm ci
npm run dev
```

El modo de desarrollo usa el backend mock por defecto. Para apuntar al servicio HTTP, configurar `VITE_COMMUNITY_BACKEND=http` y `VITE_API_BASE_URL` antes de iniciar Vite o compilar. Ejemplo sin secretos: [`frontend/.env.example`](frontend/.env.example). Al compilar con backend HTTP, Vite agrega el origen de `VITE_API_BASE_URL` a `host_permissions` del manifest; para el paquete de producción usá la URL HTTPS desplegada, no un host local.

Verificaciones:

```sh
npm test
npm run typecheck
npm run lint
npm run build
```

El build genera `frontend/dist/`, ignorado por Git. Para validar el build sin sobrescribir artefactos locales, usar una salida temporal con `npx vite build --outDir /tmp/hk-build --emptyOutDir`. Para cargar la extensión en Chrome: abrir `chrome://extensions`, habilitar modo desarrollador y elegir **Cargar descomprimida** apuntando a la carpeta compilada. En Firefox: abrir `about:debugging#/runtime/this-firefox`, elegir **Cargar complemento temporal** y seleccionar el `manifest.json` de esa carpeta (si hace falta CORS, agregar `moz-extension://<uuid>` a `CORS_ALLOWED_ORIGINS`). Para probar el flujo integrado localmente, compilar con `VITE_COMMUNITY_BACKEND=http` y `VITE_API_BASE_URL=http://127.0.0.1:3000`; los orígenes de Vite para desarrollo son `http://localhost:5173` y `http://127.0.0.1:5173` según `.env.example`.

## Desarrollo del backend

Verificaciones:

```sh
cd backend
go test ./...
```

Para levantar API + PostgreSQL localmente, desde la raíz del repo:

```sh
cp .env.example .env
docker compose up --build
```

La API queda en `http://127.0.0.1:3000` y el health check en `/healthz`. Los datos de PostgreSQL persisten en un volumen Docker; `docker compose down` lo conserva. No usar `docker compose down -v` salvo que quieras borrar esos datos.

Las pruebas de integración del repositorio se habilitan con `TEST_DATABASE_URL` apuntando a una base de pruebas donde el usuario pueda crear y borrar esquemas. Desde `backend/`, ejecutá `go test -count=1 -v ./internal/repository/postgres`. Cada prueba crea un esquema aislado y elimina únicamente ese esquema al terminar.

El proceso local requiere `DATABASE_URL` y `CORS_ALLOWED_ORIGINS`; `HTTP_ADDR` es opcional y por defecto escucha solo en `127.0.0.1:3000`. `TRUSTED_PROXY_HOPS` es opcional y vale `0` por defecto: la API toma la IP de `RemoteAddr` para el rate limit de publicaciones. Detrás de un proxy confiable (por ejemplo en staging), configurar la cantidad exacta de saltos para leer `X-Forwarded-For`; no habilitarlo si la API puede alcanzarse directamente. Compose configura `HTTP_ADDR` dentro del contenedor en `0.0.0.0:3000`, pero publica el puerto únicamente en loopback. Los valores de ejemplo son solo para desarrollo local, no para producción.

## Integración continua

GitHub Actions ejecuta en cada push a `main` y en cada PR:

- Frontend: `npm ci`, `npm test`, `npm run typecheck` y `npm run lint` con Node.js 24.
- Backend: `gofmt`, `go test -count=1 ./...` con Go según `backend/go.mod` y un servicio efímero PostgreSQL 17 para las pruebas de integración.

La contraseña de PostgreSQL del workflow es solo para ese contenedor efímero; no se configura ningún deploy desde CI.

## Flujo de contribución

1. Leer [`AGENTS.md`](AGENTS.md), la especificación relevante y el contrato API si el cambio toca ambos lados.
2. Acordar un chunk con alcance y resultado verificable.
3. Añadir o actualizar pruebas junto al cambio.
4. Ejecutar las verificaciones de la capa afectada, revisar el diff y documentar riesgos o pruebas manuales pendientes.
5. Al completar el chunk, abrir una rama desde `main`, commitear solo sus archivos, pushear la rama y abrir una PR contra `main`. No incluir cambios ajenos ni mergear la PR; el usuario la revisa y la mergea. Tras el merge, sincronizar `main` antes del próximo chunk.

No incluir secretos, tokens ni credenciales en Git. Las variables `VITE_*` se empaquetan en el cliente y son públicas.
