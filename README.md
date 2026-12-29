# Haxball Kits

Extensión de Chrome Manifest V3 para crear, guardar, compartir y aplicar configuraciones de colores de equipo de Haxball.

## Estado

El frontend permite trabajar con el servicio mock. El backend Go implementa GET/POST/DELETE, usa PostgreSQL y tiene configuración por entorno más un Compose local. Todavía faltan la integración frontend/extensión, el despliegue y las verificaciones de producción. No desplegarlo públicamente hasta cerrar el checklist de [`docs/API.md`](docs/API.md).

## Estructura

- `frontend/`: React, TypeScript, Vite, extensión Chrome y pruebas Vitest.
- `backend/`: dominio, handlers HTTP y repositorios en memoria y PostgreSQL.
- `frontend/docs/SPEC.md`: alcance y criterios funcionales/visuales del cliente.
- `docs/API.md`: contrato objetivo compartido entre frontend y backend.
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

El modo de desarrollo usa el backend mock por defecto. Para apuntar al servicio HTTP, configurar `VITE_COMMUNITY_BACKEND=http` y `VITE_API_BASE_URL` antes de iniciar Vite o compilar. Ejemplo sin secretos: [`frontend/.env.example`](frontend/.env.example).

Verificaciones:

```sh
npm test
npm run typecheck
npm run lint
npm run build
```

El build genera `frontend/dist/`, que actualmente está versionado. Revisar `git status` después de compilar y no incluir cambios generados salvo que sean parte intencional de la entrega. Para cargar la extensión: abrir `chrome://extensions`, habilitar modo desarrollador y elegir **Cargar descomprimida** apuntando a `frontend/dist/`.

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

El proceso local requiere `DATABASE_URL` y `CORS_ALLOWED_ORIGINS`; `HTTP_ADDR` es opcional y por defecto escucha solo en `127.0.0.1:3000`. Compose lo configura dentro del contenedor en `0.0.0.0:3000`, pero publica el puerto únicamente en loopback. Los valores de ejemplo son solo para desarrollo local, no para producción.

## Flujo de contribución

1. Leer [`AGENTS.md`](AGENTS.md), la especificación relevante y el contrato API si el cambio toca ambos lados.
2. Acordar un chunk con alcance y resultado verificable.
3. Añadir o actualizar pruebas junto al cambio.
4. Ejecutar las verificaciones de la capa afectada, revisar el diff y documentar riesgos o pruebas manuales pendientes.
5. Al completar el chunk, abrir una rama desde `main`, commitear solo sus archivos, pushear la rama y abrir una PR contra `main`. No incluir cambios ajenos ni mergear la PR; el usuario la revisa y la mergea. Tras el merge, sincronizar `main` antes del próximo chunk.

No incluir secretos, tokens ni credenciales en Git. Las variables `VITE_*` se empaquetan en el cliente y son públicas.
