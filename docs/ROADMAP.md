# Haxball Kits — roadmap hasta producción

Este documento guarda el plan de trabajo acordado para poder retomarlo en otra sesión. No implica que las decisiones de infraestructura estén aprobadas ni que los chunks ya estén implementados.

## Objetivo

Lanzar la extensión de Chrome con una comunidad respaldada por un backend real, persistente y desplegado. Prioridades: correctitud, legibilidad, cambios revisables y evitar abstracciones o infraestructura innecesarias.

## Estado y cuidado del árbol de trabajo

- El frontend funciona con el servicio mock. El backend tiene repositorios en memoria y PostgreSQL; el proceso local aún usa memoria y es apto solo para desarrollo hasta el wiring/configuración del chunk 4.
- Diferencias conocidas de API están anotadas en [`API.md`](API.md): el entrypoint todavía no conecta PostgreSQL ni DELETE, el adaptador de publicación envía campos de más y CORS/hosts no están preparados para producción.
- PostgreSQL está confirmado como la base de datos de producción; el proveedor de despliegue sigue abierto.
- Antes de retomar, ejecutar `git status` y revisar el trabajo local. El usuario confirmó que la eliminación de `backend/docs/TEST_SPEC.md` es intencional. `backend/main.go` es un entrypoint local sin seguimiento por ahora; el usuario autorizó completarlo e incorporarlo cuando sea necesario para integrar el servidor. **No descartar ni sobrescribir otros cambios locales sin autorización.**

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

**Proveedor todavía no decidido:** Railway es candidato para el contenedor y PostgreSQL. El usuario decidirá más adelante si acepta sus pausas/cold starts; reevaluar en el chunk 7. La estrategia de backups debe quedar definida antes de producción. Publicar en Chrome Web Store además requiere una tarifa única de registro de desarrollador; [documentación oficial](https://developer.chrome.com/docs/webstore/register).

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

### 3. Implementar persistencia — verificado localmente, PR pendiente

- [x] Implementar el repositorio PostgreSQL con pgx/v5 detrás de `ShirtRepository`.
- [x] Agregar tabla, unicidad de ID, constraints, índice de orden/paginación y migraciones SQL versionadas con historial transaccional.
- [x] Reutilizar la suite de contrato y agregar pruebas de migración idempotente y persistencia entre conexiones, aisladas por esquema.
- [x] Ejecutar las pruebas de integración con `TEST_DATABASE_URL` contra PostgreSQL real.

**Verificación:** `TEST_DATABASE_URL=… go test -count=1 ./...` y `go vet ./...` pasaron con PostgreSQL 17 en Docker. No se guardó la URL/contraseña. No se modificó ni verificó el wiring del proceso local; corresponde al chunk 4.

**Salida:** el repositorio y las migraciones persisten los datos y cumplen el contrato. El chunk queda sin commit ni PR por indicación del usuario; retomarlo para revisión/PR cuando lo solicite.

### 4. Configuración de producción y Docker local

- Añadir Dockerfile de producción y Compose local para API + DB, si la DB seleccionada lo necesita.
- Sacar direcciones, puerto y CORS hardcodeados; leer configuración/secretos de entorno y validar al iniciar.
- Agregar mínimos operativos: límite de body, timeouts HTTP, cierre ordenado y health check. No agregar capas de infraestructura no requeridas.
- Actualizar `.env.example` y documentación sin incluir secretos reales.

**Salida:** entorno local reproducible con contenedor y datos persistentes.

### 5. Integrar frontend, extensión y API

- Hacer que el adaptador HTTP emita el DTO acordado y traduzca errores por categoría.
- Configurar el host del API desplegado en el manifest del paquete de producción, no hosts locales.
- Configurar CORS para los clientes web de desarrollo y probar por separado las peticiones desde la extensión publicada.
- Verificar list/create/delete, persistencia tras reinicio y que no se filtran tokens/hashes.

**Verificación:** frontend `npm test`, `npm run typecheck`, `npm run lint`, build con cuidado porque `frontend/dist/` está versionado; prueba manual en Chrome.

**Salida:** flujo frontend → API funciona desde el popup real.

### 6. CI mínima

- Workflow de GitHub Actions con tests/typecheck/lint del frontend y `go test`/`gofmt` del backend.
- Agregar integración con DB solo de forma reproducible y útil; no desplegar desde CI todavía.

**Salida:** los cambios que rompen una capa se detectan automáticamente.

### 7. Deploy a staging

- Crear primero entorno de staging en el proveedor elegido.
- Configurar URL HTTPS, variables secretas, orígenes, host permissions y esquema.
- Probar build de contenedor, health check, smoke tests de los tres endpoints, reinicio/redeploy y límites del free tier.
- Confirmar gasto/uso real y comportamiento de cold starts; no asumir que el servicio queda siempre disponible por ser $0.

**Salida:** staging funcional y costo/limitaciones observados.

### 8. Checklist de release y producción

- Hacer y restaurar un backup de prueba; definir quién y cómo recupera datos.
- Confirmar mitigación mínima contra spam y límites de almacenamiento/requests.
- Revisar logs sin credenciales, alertas de disponibilidad/consumo y respuesta ante DB caída.
- Probar manualmente `/colors` en Haxball; el envío sintético no se considera validado solo por tests.
- Preparar paquete y publicación Chrome Web Store; aceptar conscientemente límites del hosting gratuito o aprobar costo para disponibilidad superior.

**Salida:** release solo después de comprobar los flujos críticos y aceptar los riesgos residuales.

## Cómo retomar

Al abrir otra sesión, indicar: “Leé `AGENTS.md`, `docs/ROADMAP.md` y `docs/API.md`; revisá el estado de Git y retomemos el próximo chunk pendiente sin descartar cambios locales”. El primer paso sigue siendo el chunk 0.
