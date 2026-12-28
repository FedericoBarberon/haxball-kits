# Haxball Kits

Extensión de Chrome Manifest V3 para crear, guardar, compartir y aplicar configuraciones de colores de equipo de Haxball.

## Estado

El frontend permite trabajar con el servicio mock. Existe un backend Go en desarrollo, pero todavía no está listo para producción: el borrado HTTP está pendiente, la persistencia es en memoria y quedan diferencias con el contrato API. No desplegarlo públicamente hasta cerrar el checklist de [`docs/API.md`](docs/API.md).

## Estructura

- `frontend/`: React, TypeScript, Vite, extensión Chrome y pruebas Vitest.
- `backend/`: dominio, handlers HTTP, repositorio e implementación actual en memoria.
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

```sh
cd backend
go test ./...
go run .
```

El servidor actual es solo para desarrollo. Usa datos volátiles en memoria y valores de CORS/origen fijos; no representa un despliegue de producción.

## Flujo de contribución

1. Leer [`AGENTS.md`](AGENTS.md), la especificación relevante y el contrato API si el cambio toca ambos lados.
2. Acordar un chunk con alcance y resultado verificable.
3. Añadir o actualizar pruebas junto al cambio.
4. Ejecutar las verificaciones de la capa afectada, revisar el diff y documentar riesgos o pruebas manuales pendientes.
5. Al completar el chunk, abrir una rama desde `main`, commitear solo sus archivos, pushear la rama y abrir una PR contra `main`. No incluir cambios ajenos ni mergear la PR; el usuario la revisa y la mergea. Tras el merge, sincronizar `main` antes del próximo chunk.

No incluir secretos, tokens ni credenciales en Git. Las variables `VITE_*` se empaquetan en el cliente y son públicas.
