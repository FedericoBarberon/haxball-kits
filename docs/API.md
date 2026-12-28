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

Éxito `201`:

```json
{ "ownerToken": "<token aleatorio del servidor>" }
```

- El servidor asigna `createdAt`, valida el payload y guarda solo el hash del token de propietario.
- Campos prohibidos o desconocidos se rechazan con `400`; no se confía en valores enviados por el cliente para campos asignados por el servidor.
- Un ID ya publicado devuelve `409`.
- El cuerpo máximo es 2 KiB; excederlo devuelve `413`.
- Límite inicial: 20 intentos `POST` por IP por hora; al excederlo, `429` con `Retry-After` y `{ "error": "..." }`. Usar la IP entregada por el host/proxy confiable, no un `X-Forwarded-For` arbitrario del cliente. Mantener el contador temporal en memoria, no persistir ni registrar IPs; empezar con una instancia. Si se escala a varias instancias, mover el límite al edge o a un contador compartido antes de hacerlo.

### `DELETE /shirts/{id}`

Header requerido: `X-Owner-Token: <ownerToken>`.

- `204` sin cuerpo: borrado exitoso.
- `400`: ID inválido.
- `401`: falta el token.
- `403`: token incorrecto.
- `404`: camiseta inexistente.
- El servidor hashea el token recibido antes de compararlo; solo elimina después de validar la autoría.

## Errores

Todos los errores con cuerpo usan `Content-Type: application/json` y la forma `{ "error": "mensaje" }`. Los `500` no revelan detalles internos. El frontend traduce errores HTTP a errores de aplicación; errores de validación, conflicto, autorización, ausencia y red no deben confundirse.

## Requisitos para extensión y despliegue

- El despliegue público debe usar HTTPS.
- Configurar permisos de host en el manifest para el API desplegado. Para clientes web de desarrollo, CORS debe usar orígenes permitidos explícitos y admitir `GET`, `POST`, `DELETE`, `OPTIONS` más headers `Content-Type`, `X-Owner-Token`. No usar un comodín como sustituto de una política de origen. Verificar por separado el flujo de red de la extensión publicada y el de Vite en desarrollo.
- No agregar credenciales privadas al manifest ni a variables `VITE_*`.
- Definir límites de body/paginación y mensajes seguros. No registrar tokens ni hashes.
- Para producción, el backend necesita almacenamiento persistente, configuración por entorno, HTTPS en el borde y una estrategia operable de backups/recuperación. PostgreSQL está seleccionado; el proveedor de despliegue y la estrategia de backups siguen pendientes. El repositorio en memoria no es válido para producción.

## Diferencias conocidas con la implementación

- No hay handler ni ruta `DELETE /shirts/{id}`.
- La lista del backend serializa `createdAt` como timestamp RFC3339; el frontend espera epoch en milisegundos.
- El adaptador HTTP serializa el objeto `Shirt` completo al publicar, mientras el request del backend excluye `createdAt`. El adaptador debe enviar el DTO definido arriba.
- El handler actual acepta `pageSize=0` y `json.Unmarshal` ignora campos desconocidos; ambos comportamientos difieren del contrato objetivo.
- El servidor de `backend/main.go` usa repositorio en memoria, origen CORS fijo de Vite y no permite `X-Owner-Token` en CORS.
- El manifest solo declara permisos de host para Haxball, no para el API.
- El backend recorta silenciosamente el nombre y cuenta bytes UTF-8; el cliente rechaza espacios al borde y cuenta unidades UTF-16. Ambas implementaciones deben migrar a rechazar espacios al borde y contar puntos de código Unicode según este contrato.
- El POST todavía no aplica el límite acordado de 20 intentos/IP/hora ni el límite de body de 2 KiB; son parte del chunk de implementación HTTP.

Estas diferencias son trabajo pendiente, no comportamiento garantizado del contrato.
