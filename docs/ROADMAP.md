# Haxball Kits — roadmap hasta producción

Este documento guarda el plan de trabajo acordado para poder retomarlo en otra sesión. No implica que las decisiones de infraestructura estén aprobadas ni que los chunks ya estén implementados.

## Objetivo

Lanzar la extensión de Chrome con una comunidad respaldada por un backend real, persistente y desplegado. Prioridades: correctitud, legibilidad, cambios revisables y evitar abstracciones o infraestructura innecesarias.

## Estado y cuidado del árbol de trabajo

- El frontend funciona con el servicio mock y con el adaptador HTTP; el build de la extensión agrega a `host_permissions` el origen configurado en `VITE_API_BASE_URL`. El backend tiene repositorios en memoria y PostgreSQL; el entrypoint local usa PostgreSQL y el Compose de desarrollo quedó implementado en el chunk 4. GitHub Actions ejecuta las verificaciones del frontend y del backend con PostgreSQL 17. El backend incorpora el hardening de seguridad previo a staging (validación de `Content-Type`, contexto de request, borrado atómico, `TRUSTED_PROXY_HOPS`, headers `no-store`/`nosniff` y tope de 10 000 camisetas).
- Diferencias conocidas de API están anotadas en [`API.md`](API.md): el host HTTPS desplegado es `https://haxball-kits.onrender.com` y el backup/restore quedó documentado en [`BACKUP.md`](BACKUP.md). La extensión publicada con su ID definitivo y el origen de la extensión publicada siguen pendientes.
- PostgreSQL está confirmado como la base de datos de producción. Para **staging y producción** el usuario eligió **Neon** para PostgreSQL y **Render** solo para la API, usando únicamente free tiers porque el proyecto no genera ingresos. Se aceptan scale-to-zero/cold starts, suspensión de instancias free y ausencia de SLA; Neon Free tiene límites de almacenamiento/cómputo y retención limitada de backups. El usuario decidió promover el mismo servicio de Render y el branch `production` de Neon a producción; si más adelante hace falta staging, se crea una branch de Neon y un web service free aparte en Render.
- Antes de retomar, ejecutar `git status` y revisar el trabajo local. El usuario confirmó que la eliminación de `backend/docs/TEST_SPEC.md` es intencional. El `backend/main.go` local se integró al chunk 4 con autorización del usuario. **No descartar ni sobrescribir otros cambios locales sin autorización.**

## Decisiones de infraestructura pendientes

### Base de datos

- **Decisión confirmada: PostgreSQL.** Implementar un esquema pequeño detrás de la interfaz de repositorio existente, sin ORM salvo que aparezca una necesidad concreta.
- SQLite queda descartada para el alcance actual; no mantener dos implementaciones persistentes en paralelo.

### Despliegue gratuito investigado

Investigación de fuentes oficiales a fecha **2026-12-28**. Los límites pueden cambiar; verificar de nuevo antes de crear recursos.

- **Railway Free:** candidato Docker más directo: plan de $0 con $5 mensuales de uso, Postgres disponible, volumen de 0,5 GB; los servicios duermen con inactividad y se detienen al agotar el crédito. Adecuado para staging/uso de baja frecuencia si se aceptan pausas; no es una garantía de disponibilidad continua. [Free plan](https://docs.railway.com/pricing/free-plan), [volúmenes](https://docs.railway.com/volumes).
- **Neon Free:** PostgreSQL administrado con 1 GB de almacenamiento por proyecto, 100 CU-hours y 5 GB de transferencia; compute scale-to-zero tras 5 minutos. Requiere alojar la API en otro proveedor. [Pricing](https://neon.tech/pricing).
- **Cloud Run:** cuota gratuita request-based que incluye hasta 2 millones de solicitudes al mes, sujeta a cuotas y región; requiere controlar facturación y servicios auxiliares. Su filesystem es efímero, por lo que no usar SQLite local ahí. [Pricing](https://cloud.google.com/run/pricing), [container runtime](https://docs.cloud.google.com/run/docs/container-contract).
- **Oracle Always Free VM:** puede alojar Docker y almacenamiento persistente, pero aumenta sustancialmente la operación (actualizaciones, seguridad, backups y monitoreo) y está sujeta a disponibilidad/capacidad regional. [FAQ](https://www.oracle.com/cloud/free/faq/).
- **Render Free:** no recomendado para producción por su propia documentación; filesystem efímero y PostgreSQL Free que expira a los 30 días. [Free instances](https://render.com/docs/free).

SQLite puede ser adecuado para un sitio de poco tráfico, pero solo con almacenamiento persistente, un proceso/host coordinando la DB y una política de backups. SQLite permite muchas lecturas, pero un solo escritor a la vez. [SQLite: usos apropiados](https://sqlite.org/whentouse.html), [WAL](https://www.sqlite.org/wal.html).

**Proveedor decidido para staging y producción: Neon (PostgreSQL) + Render (API), en free tiers.** La base se aloja en Neon y en Render corre solo el contenedor de la API, sin PostgreSQL de Render. Se acepta que Neon haga scale-to-zero (límites: 1 GB de storage, 100 CU-hours y 5 GB de transferencia según la investigación) y que Render free duerma, sin disponibilidad garantizada. El backup de producción se mitiga con un `pg_dump` periódico y una restauración de prueba, ya que la retención del free tier es limitada; si el proyecto crece o aparecen datos críticos, revisar planes pagos u otro proveedor. Publicar en Chrome Web Store además requiere una tarifa única de registro de desarrollador (no recurrente); [documentación oficial](https://developer.chrome.com/docs/webstore/register).

## Chunks

Cada chunk termina con verificaciones, diff revisado, resumen y pendientes explícitos; luego se crea una rama desde `main`, se hace commit solo de los cambios del chunk, se pushea la rama y se abre una PR contra `main`. No incluir cambios locales ajenos ni mergear la PR: el usuario la revisa y la mergea. Tras el merge, sincronizar `main` antes del siguiente chunk. Si no se puede crear la PR con las herramientas disponibles, no afirmar que está abierta: pushear la rama y entregar el enlace de comparación. Si el remoto o el alcance del commit no están claros, detenerse y consultar. No descartar trabajo preexistente.

### 0. Revisar baseline y confirmar decisiones — completado (c4ad84c)

- [x] Revisar `git status` y preservar los cambios locales existentes.
- [x] Confirmar PostgreSQL como única base de datos persistente.
- [x] Dejar la elección del proveedor y la tolerancia a pausas/cold starts para el chunk 7.
- [x] Confirmar que la eliminación de `backend/docs/TEST_SPEC.md` es intencional y que `backend/main.go` y los dos archivos `httpapi` quedan sin commit hasta trabajarlos.

**Salida:** baseline revisado, PostgreSQL decidido y trabajo local preservado. El proveedor y los backups quedan como decisiones de producción pendientes.

### 1. Ratificar contrato API y política de publicación — completado (96c8d16)

- [x] Definir `createdAt` como epoch-ms, DTO de creación sin campos asignados por el servidor, UUID canónico y paginación positiva (default page 1, pageSize 20, máximo 1000).
- [x] Definir nombres de 1–24 puntos de código Unicode, rechazando espacios al borde.
- [x] Para publicación anónima: máximo 20 intentos POST/IP/hora, body máximo 2 KiB y `429` con `Retry-After`; contador temporal no persistido ni logueado. Iniciar con una instancia y mover el límite a un componente compartido antes de escalar.
- [x] Registrar códigos de error, incluido `413` para body excesivo y `429` para límite excedido, en `docs/API.md`.

**Salida:** contrato de API y mitigación inicial de abuso aprobados. Los handlers, adaptador HTTP y pruebas que deben cumplirlo son el chunk 2.

### 2. Completar HTTP con el repositorio en memoria

- [x] Implementar y registrar `DELETE /shirts/{id}` con validación de `X-Owner-Token`.
- [x] Alinear GET/POST con el contrato: `createdAt`, DTO de creación, campos desconocidos/prohibidos, paginación, nombres Unicode y mapeo de errores.
- [x] Aplicar body máximo 2 KiB y límite de 20 POST/IP/hora con `413`/`429` y `Retry-After`.
- [x] Agregar pruebas `httptest` para éxito, validaciones, errores, rate limit y protección del token.
- [x] Mantener el repositorio en memoria para pruebas rápidas.
- [x] El router se expone desde `httpapi.NewRouter`; el proceso HTTP/CORS sigue pendiente y `backend/main.go` local se preserva fuera del commit.

**Verificación:** `go test ./...` pasó. No cambió el cliente HTTP; no se ejecutaron pruebas del frontend.

**Salida:** GET, POST y DELETE conformes al contrato en el router reusable, verificados sin una DB externa. No implica configuración de producción ni verificación de navegador.

### 3. Implementar persistencia — completado (PR #3, merge 76ca532)

- [x] Implementar el repositorio PostgreSQL con pgx/v5 detrás de `ShirtRepository`.
- [x] Agregar tabla, unicidad de ID, constraints, índice de orden/paginación y migraciones SQL versionadas con historial transaccional.
- [x] Reutilizar la suite de contrato y agregar pruebas de migración idempotente y persistencia entre conexiones, aisladas por esquema.
- [x] Ejecutar las pruebas de integración con `TEST_DATABASE_URL` contra PostgreSQL real.

**Verificación:** `TEST_DATABASE_URL=… go test -count=1 ./...` y `go vet ./...` pasaron con PostgreSQL 17 en Docker. No se guardó la URL/contraseña. No se modificó ni verificó el wiring del proceso local; corresponde al chunk 4.

**Salida:** el repositorio y las migraciones persisten los datos y cumplen el contrato; la PR #3 se mergeó. `main` se sincronizó antes de iniciar el chunk 4.

### 4. Configuración de producción y Docker local — completado (PR #4, merge 1180556)

- [x] Añadir Dockerfile y Compose local para API + PostgreSQL con volumen persistente.
- [x] Sacar direcciones, puerto y CORS hardcodeados; leer configuración del entorno y validarla al iniciar.
- [x] Agregar timeouts HTTP, cierre ordenado y health check; mantener el límite de body ya existente.
- [x] Actualizar `.env.example` y documentación sin credenciales reales.
- [x] Construir/levantar Compose y probar salud, preflight CORS y los flujos GET/POST/DELETE.

**Verificación:** con `TEST_DATABASE_URL`, `go test -count=1 ./...` y `go vet ./...` pasaron; `docker compose --env-file .env.example config` es válido. El usuario levantó Compose porque el agente no tiene permiso al socket Docker. Smoke HTTP: `/healthz` `204`, `GET /shirts` `200`, preflight CORS `204` con headers requeridos, `POST` `201`, `DELETE` `204` y el registro desaparece del listado. El volumen PostgreSQL es nombrado y no se probó `down -v`.

**Salida:** entorno local API + PostgreSQL reproducible con almacenamiento en volumen. No implica verificación del navegador, extensión publicada ni despliegue.

### 5. Integrar frontend, extensión y API — completado (PR #5, merge 3f95335)

- [x] Hacer que el adaptador HTTP emita el DTO acordado, normalice colores y traduzca errores por categoría; alinear el mock.
- [x] Configurar el host del API en el manifest del paquete de producción a partir de `VITE_API_BASE_URL`, manteniendo solo Haxball en modo mock.
- [x] Configurar CORS para los clientes web de desarrollo y verificar por separado las peticiones desde el popup real de la extensión.
- [x] Verificar list/create/delete, persistencia tras reinicio de procesos API y que no se filtran tokens/hashes.

**Verificación:** frontend `npm test` (37 tests), `npm run typecheck`, `npm run lint` (solo warnings preexistentes), `npx tsc -b` y builds temporales con mock, API local y URL HTTPS de ejemplo revisando el `manifest.json` generado. `go test -count=1 ./...` y `go vet ./...` pasaron. Contra el stack Compose local se probó CORS desde Vite en desarrollo (GET/POST/DELETE en navegador), flujo real del popup en Chrome (crear/publicar/listar/borrar, sin token en DOM), persistencia con dos procesos API nuevos contra PostgreSQL y limpieza posterior, sin imprimir tokens. El build no tocó `frontend/dist/` (ignorado por Git); no se probó `down -v` ni el envío de `/colors` en Haxball.

**Salida:** flujo frontend → API funciona desde el popup real local con PostgreSQL. Quedan para el deploy el host HTTPS real, el origen de la extensión publicada y las pruebas manuales en Haxball.

### 6. CI mínima — completado (PR #6, merge c03d634)

- [x] Agregar workflow de GitHub Actions con `npm test`, `npm run typecheck` y `npm run lint` del frontend.
- [x] Ejecutar `gofmt` y `go test ./...` del backend en CI.
- [x] Incluir PostgreSQL 17 como servicio efímero para correr las pruebas de integración con `TEST_DATABASE_URL`; sin deploy desde CI.

**Verificación:** el workflow `CI` de la PR #6 pasó en GitHub Actions (jobs Frontend y Backend, con PostgreSQL 17 efímero). En local también pasaron `npm ci`, `npm test`, `npm run typecheck`, `npm run lint`, `gofmt -l .`, `go test -count=1 ./...` y la suite de integración contra PostgreSQL.

**Salida:** cada push a `main` y cada PR ejecutan las verificaciones de frontend y backend, incluidas las pruebas de integración aisladas con PostgreSQL.

### 6.1 Hardening de seguridad previo a staging — completado (PR #7, merge de94aaa)

- [x] Exigir `Content-Type: application/json` en `POST /shirts` (`415` si falta o es distinto) para bloquear publicaciones simples cross-origin.
- [x] Propagar el contexto del request a todas las operaciones del repositorio para cancelar consultas si se corta la petición.
- [x] Reemplazar el borrado en dos pasos por `DeleteOwned`, que elimina condicionalmente por `id` y hash del token en una sola operación.
- [x] Preparar el rate limit detrás de proxies con `TRUSTED_PROXY_HOPS` explícito (0 por defecto), usando la entrada correcta de `X-Forwarded-For` y fallando cerrado si falta o es inválida.
- [x] Mapear `415` a `INVALID_INPUT` en el adaptador HTTP del frontend y actualizar contrato, README y ejemplos de entorno.

**Verificación:** backend `go test -count=1 ./...` con `TEST_DATABASE_URL` (incluye contrato y persistencia PostgreSQL), `go vet ./...`, `gofmt -l .`; frontend `npm test` (38 tests), `npm run typecheck` y `npm run lint` (solo warnings preexistentes). Smoke test real contra PostgreSQL: `415` sin `Content-Type` o con `text/plain`, `201` con JSON, `403` con token incorrecto, `204` con token correcto, `404` al repetir el borrado, lista vacía y logs sin tokens. No se repitió la prueba manual del popup en Chrome porque la respuesta pública y el flujo de éxito no cambiaron.

**Salida:** backend listo para exponerse detrás de un proxy confiable en staging; el límite de almacenamiento/moderación y los backups/operación quedan para el chunk 8.

### 6.2 Compatibilidad con Firefox — PR abierta

- [x] Aceptar orígenes explícitos `moz-extension://<uuid>` en `CORS_ALLOWED_ORIGINS` y cubrirlos con pruebas de config y CORS.
- [x] Agregar `browser_specific_settings.gecko` al manifest para cargar el complemento MV3 en Firefox.
- [x] Usar la API `browser` con respaldo en `chrome` para consultar la pestaña activa e inyectar el comando en el juego.
- [x] Documentar carga temporal en Firefox, CORS del origen `moz-extension` y estado de verificación manual.

**Verificación:** backend `gofmt -l .`, `go vet ./...` y `go test -count=1 ./...`; frontend `npm test`, `npm run typecheck`, `npm run lint` y build temporal revisando `manifest.json`. La prueba manual en Firefox/Haxball contra el API local queda pendiente.

**Salida:** el mismo build puede cargarse como extensión temporal en Firefox y la API acepta su origen de extensión en CORS.

### 7. Deploy a staging — completado

- [x] Crear la base PostgreSQL en Neon y guardar la connection string con TLS (`sslmode=require`) como secreto en Render; el rol aplicó las migraciones (tablas, constraints y advisory lock).
- [x] Crear en Render un web service Docker solo para la API (root directory `backend`), con health check `/healthz`, `HTTP_ADDR=0.0.0.0:10000`, `CORS_ALLOWED_ORIGINS` y `TRUSTED_PROXY_HOPS=1`.
- [x] Configurar URL HTTPS `https://haxball-kits.onrender.com` y build de la extensión con `host_permissions` para esa URL.
- [x] Probar health check, smoke tests de los tres endpoints, CRUD manual desde Chrome y Firefox, `/colors` en Haxball, persistencia entre redeploys y cold start.
- [x] Verificar `TRUSTED_PROXY_HOPS=1` contra el proxy de Render: un `X-Forwarded-For` falsificado no crea cupos nuevos y el `429` aparece al agotarse el límite por la IP real.

**Verificación:** smoke HTTP contra `https://haxball-kits.onrender.com`: `/healthz` `204`, `GET` inicial vacío, preflight CORS permitido con headers y rechazado sin `Access-Control-Allow-Origin`, `POST` sin `Content-Type` `415`, `POST` válido `201`, `GET` con DTO público sin token/hash, `DELETE` con token incorrecto `403`, correcto `204`, repetido `404`. Publicar/listar/borrar probado manualmente en Chrome y Firefox; `/colors` probado manualmente en Haxball. La camiseta de prueba persistió tras un redeploy de Render y tras 17 minutos de inactividad el primer `GET /shirts` tardó 14,15 s (cold start de Render + Neon) contra 0,51 s y 0,40 s en caliente. Los tests de integración con `TEST_DATABASE_URL` no funcionan contra Neon porque no aplica el `search_path` de `RuntimeParams` usado para aislar esquemas; siguen ejecutándose contra PostgreSQL local/CI y no deben correr contra el branch con datos reales. El deploy actual usa un solo servicio de Render y el branch `production` de Neon, funcionando como staging; queda pendiente decidir si antes del release se crea un entorno staging separado (branch + servicio free) o se promueve este mismo servicio a producción y se limpia la camiseta de prueba.

**Salida:** flujo desplegado con Neon + Render validado de punta a punta en Chrome, Firefox y Haxball; costo/limitaciones observados: cold start de ~14 s tras inactividad y sin SLA en free tiers.

### 8. Checklist de release y producción — en curso

#### 8.1 Hardening de producción — completado (PR #12, merge c33775d)

- [x] Agregar `Cache-Control: no-store` y `X-Content-Type-Options: nosniff` a todas las respuestas (incluidos preflight y `/healthz`).
- [x] Imponer un tope total de 10 000 camisetas con error `507` y mensaje `CAPACITY` en el frontend; PostgreSQL lo serializa con un advisory lock transaccional.
- [x] Registrar el contrato actualizado en [`API.md`](API.md) y verificar con tests de backend/frontend y CI (incluido PostgreSQL 17).

#### 8.2 Backup y restauración — verificado (2026-12-31)

- [x] Documentar responsable, frecuencia, comandos y recuperación en [`BACKUP.md`](BACKUP.md). El free tier de Neon no garantiza retención; al momento de la prueba el proyecto tenía 6 horas de historial.
- [x] Hacer un `pg_dump` del branch `production` con PostgreSQL 18.7 y restaurarlo en una instancia local temporal de PostgreSQL 18 (sin tocar Neon).
- [x] Verificar migraciones, fila pública existente, arranque del backend contra la base restaurada, `/healthz` `204`, `GET /shirts` y headers; `POST`/`DELETE` de humo sobre la copia.
- [ ] Repetir el backup antes del release y después de cada cambio de esquema; conservar copias privadas fuera del repo.

#### Pendiente antes de publicar

- [x] Probar manualmente `/colors` en Haxball (verificado en el chunk 7).
- [x] Limpiar la camiseta de prueba `Prueba` de la base de producción.
- [ ] Revisar logs sin credenciales y respuesta ante caída de DB (monitoreo/alertas solo si no implican costo).
- [x] Definir el ID de Firefox para AMO: `{a2de0614-5bc4-4f81-98eb-bf6823e967c5}` en `frontend/public/manifest.json`.
- [x] Preparar el paquete de producción con `VITE_API_BASE_URL=https://haxball-kits.onrender.com`, manifest con el ID definitivo de Firefox y ZIP raíz verificado (`manifest.json`, `host_permissions` HTTPS y sin hosts locales).
- [x] Publicar la política de privacidad en [`PRIVACY.md`](PRIVACY.md).
- [ ] Probar manualmente el paquete y publicar en Chrome Web Store (tarifa única) y addons.mozilla.org; aceptar explícitamente cold starts y falta de SLA de los free tiers de Neon y Render.
- [ ] Verificar la extensión publicada con su ID definitivo y repetir el smoke test público después del redeploy con el hardening.

**Salida:** release en free tiers solo después de comprobar los flujos críticos, el backup/restore y aceptar los riesgos residuales (sin ingresos, sin costos recurrentes).

## Cómo retomar

Al abrir otra sesión, indicar: “Leé `AGENTS.md`, `docs/ROADMAP.md` y `docs/API.md`; revisá el estado de Git y retomemos el próximo chunk pendiente sin descartar cambios locales”. El primer paso sigue siendo el chunk 0.
