# Contrato de API — Haxball Kits

Este es el contrato objetivo entre la extensión y el servicio de comunidad. La implementación actual es parcial; las diferencias conocidas están al final. Los cambios al contrato deben acordarse y reflejarse en frontend, backend y pruebas en el mismo chunk.

## Convenciones

- Base URL configurada en el frontend con `VITE_API_BASE_URL`.
- JSON UTF-8. Los errores con cuerpo usan `{ "error": "..." }`.
- Los endpoints no requieren cuenta. La autoría para borrar se comprueba con un `ownerToken` aleatorio generado por el servidor.
- IDs: UUID canónico en minúsculas, generado por el cliente. Una camiseta mantiene el mismo ID en el almacenamiento local y en la comunidad.
- `createdAt`: epoch en milisegundos (entero), asignado por el servidor al publicar. Las camisetas se listan por `createdAt` descendente.
- La representación pública de `Shirt` contiene únicamente `id`, `name`, `angle`, `textColor`, `colors` y `createdAt`. Nunca incluye el token ni su hash.
- Nombre: de 1 a 24 puntos de código Unicode, sin espacios al inicio o al final. No contar grafemas visuales: eso requeriría una regla y dependencias adicionales.
- Colores: `#RRGGBB`; el servidor valida y normaliza a minúsculas al guardar.

## Endpoints

### `GET /shirts?page=1&pageSize=12`

Respuesta `200`:

```json
{
  "items": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "Clásica",
      "angle": 45,
      "textColor": "#ffffff",
      "colors": ["#ffffff", "#ff0000"],
      "createdAt": 1767225600000
    }
  ],
  "total": 1
}
```

- `total` cuenta todos los resultados, no solo los de la página.
- Orden descendente por `createdAt`; el cliente pide normalmente 12 elementos por página.
- Valores objetivo: `page` por defecto 1; `pageSize` por defecto 20, mínimo 1 y máximo 1000. Un valor inválido devuelve `400`; el máximo se limita a 1000. Estos defaults conservan el comportamiento actual del handler; el frontend manda ambos parámetros.
- Una colección vacía se representa con `items: []`, no `null`.

### `POST /shirts`

El cliente envía `id`, `name`, `angle`, `textColor` y `colors`. No envía `createdAt`, `ownerToken` ni datos internos. El adaptador HTTP debe construir este DTO explícitamente aunque reciba un objeto `Shirt` local.

Requiere `Content-Type: application/json` (se admiten parámetros como `charset=utf-8`). Si falta o indica otro tipo, responde `415` con `{ "error": "..." }` y no procesa el cuerpo. Esto evita que un sitio externo publique mediante un `POST` simple `no-cors` o un formulario.

Éxito `201`:

```json
{ "ownerToken": "<token aleatorio del servidor>" }
```

- El servidor asigna `createdAt`, valida el payload y guarda solo el hash del token de propietario.
- Campos prohibidos o desconocidos se rechazan con `400`; no se confía en valores enviados por el cliente para campos asignados por el servidor.
- Un ID ya publicado devuelve `409`.
- Si la comunidad alcanza el tope de 10 000 camisetas guardadas, un ID nuevo devuelve `507` con `{ "error": "..." }`; un ID existente sigue devolviendo `409`.
- El cuerpo máximo es 2 KiB; excederlo devuelve `413`.
- Límite inicial: 20 intentos `POST` por IP por hora; al excederlo, `429` con `Retry-After` y `{ "error": "..." }`. Por defecto la IP se toma de `RemoteAddr`, sin confiar en `X-Forwarded-For`. Si la API corre detrás de una cadena de proxies confiables, configurar `TRUSTED_PROXY_HOPS` con la cantidad exacta de saltos: la API selecciona la entrada de `X-Forwarded-For` correspondiente desde la derecha, ignora valores inyectados a la izquierda y falla cerrado a `unknown` si el header falta o es inválido. No habilitarlo si la API puede alcanzarse directamente sin esos proxies. Mantener el contador temporal en memoria, no persistir ni registrar IPs; empezar con una instancia. Si se escala a varias instancias, mover el límite al edge o a un contador compartido antes de hacerlo.

### `DELETE /shirts/{id}`

Header requerido: `X-Owner-Token: <ownerToken>`.

- `204` sin cuerpo: borrado exitoso.
- `400`: ID inválido.
- `401`: falta el token.
- `403`: token incorrecto.
- `404`: camiseta inexistente.
- El servidor hashea el token recibido y elimina condicionalmente por `id` y hash del token en una sola operación de repositorio; si la camiseta existe con otro token devuelve `403`, si no existe `404`. Nunca borra una camiseta con token distinto.

## Errores

Todos los errores con cuerpo usan `Content-Type: application/json` y la forma `{ "error": "mensaje" }`. Los `500` no revelan detalles internos. El frontend traduce errores HTTP a errores de aplicación; errores de validación, conflicto, autorización, ausencia, capacidad y red no deben confundirse.

Todas las respuestas de la API (incluido `/healthz` y los preflights CORS) incluyen `Cache-Control: no-store` y `X-Content-Type-Options: nosniff`. Las respuestas con token de propietario nunca deben quedar en cachés intermedias.

## Requisitos para extensión y despliegue

- El despliegue público debe usar HTTPS.
- Configurar permisos de host en el manifest para el API desplegado. Para clientes web de desarrollo y orígenes de extensión, CORS debe usar orígenes permitidos explícitos (`http`, `https`, `chrome-extension`, `moz-extension`) y admitir `GET`, `POST`, `DELETE`, `OPTIONS` más headers `Content-Type`, `X-Owner-Token`. No usar un comodín como sustituto de una política de origen. Verificar por separado el flujo de red de la extensión publicada, el complemento temporal de Firefox y el de Vite en desarrollo.
- No agregar credenciales privadas al manifest ni a variables `VITE_*`.
- Definir límites de body/paginación y mensajes seguros. No registrar tokens ni hashes.
- Para producción, el backend necesita almacenamiento persistente, configuración por entorno, HTTPS en el borde y una estrategia operable de backups/recuperación. PostgreSQL está seleccionado y el proveedor elegido es Neon + Render en free tiers; la estrategia de backups debe quedar probada con un `pg_dump` y una restauración antes del release. El repositorio en memoria no es válido para producción.

## Diferencias conocidas con la implementación

- `internal/httpapi.NewRouter` registra GET, POST y DELETE y el entrypoint lo conecta al repositorio PostgreSQL. `DATABASE_URL`, `HTTP_ADDR`, `CORS_ALLOWED_ORIGINS` y `TRUSTED_PROXY_HOPS` (0 por defecto) se validan al iniciar; CORS no acepta comodines y admite orígenes explícitos `http`, `https`, `chrome-extension` y `moz-extension`. El límite usa `RemoteAddr` por defecto o la extracción configurada con `TRUSTED_PROXY_HOPS` según se describe arriba. El limiter mantiene hasta 4096 ventanas por proceso y rechaza con `429` IPs nuevas al saturarse. El tope de 10 000 camisetas se aplica en ambos repositorios y en PostgreSQL se serializa con un advisory lock transaccional. HTTPS, host externo, orígenes de la extensión publicada y backups/despliegue siguen pendientes.
- El adaptador HTTP del frontend ya construye el DTO público de creación, normaliza los colores de la respuesta a mayúsculas y traduce los estados HTTP a errores de aplicación diferenciados (incluido `507` como `CAPACITY`). El mock replica esas reglas.
- El manifest de build agrega a `host_permissions` el origen configurado en `VITE_API_BASE_URL` cuando `VITE_COMMUNITY_BACKEND=http`; en modo `mock` solo conserva Haxball. El build local puede apuntar a `http://127.0.0.1:3000`; el paquete de producción debe compilarse con la URL HTTPS desplegada para no incluir hosts locales.
- Se verificó el popup real en Chrome y Firefox contra `https://haxball-kits.onrender.com` con PostgreSQL en Neon: listar, publicar y borrar, persistencia entre redeploys, `/colors` manual en Haxball y `TRUSTED_PROXY_HOPS=1` contra el proxy de Render. Las peticiones de la extensión usan `host_permissions`; el backend también admite orígenes explícitos `chrome-extension://<id>` y `moz-extension://<uuid>` en `CORS_ALLOWED_ORIGINS` si un navegador lo requiere. El servicio actual de Render y el branch `production` de Neon se promueven a producción; falta verificar la extensión publicada con su ID definitivo y completar el checklist de release.

Estas diferencias son trabajo pendiente, no comportamiento garantizado del contrato.
