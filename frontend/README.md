# Haxball Kits — frontend

Cliente React/TypeScript de la extensión para Chrome y Firefox. La especificación funcional está en [`docs/SPEC.md`](docs/SPEC.md); las reglas compartidas del repo están en [`../AGENTS.md`](../AGENTS.md) y el contrato HTTP en [`../docs/API.md`](../docs/API.md).

## Desarrollo

```sh
npm ci
npm run dev
```

Por defecto se usa `MockCommunityService`, sin backend. Para el adaptador HTTP, configurar `VITE_COMMUNITY_BACKEND=http` y `VITE_API_BASE_URL`; ver [`.env.example`](.env.example). Al compilar con backend HTTP, Vite agrega el origen de `VITE_API_BASE_URL` a `host_permissions` del manifest; el paquete de producción debe usar la URL HTTPS desplegada, no un host local. Las variables `VITE_*` quedan visibles en el bundle: no guardar secretos ahí.

## Checks

```sh
npm test
npm run typecheck
npm run lint
npm run build
```

`npm run build` genera `dist/`, ignorado por Git. Para validar el build sin sobrescribir artefactos locales, usar `npx vite build --outDir /tmp/hk-build --emptyOutDir` después de `npm run typecheck`.

## Cargar en Chrome

1. Ejecutar el build (con `VITE_COMMUNITY_BACKEND=http` y `VITE_API_BASE_URL` si se prueba contra la API local).
2. Abrir `chrome://extensions` y habilitar modo desarrollador.
3. Seleccionar **Cargar descomprimida** y elegir `dist/` o la salida temporal del build.
4. El popup usa el `host_permissions` del manifest para llamar al API; los orígenes web de Vite en `.env.example` quedan permitidos por CORS para el desarrollo sin extensión.

## Cargar en Firefox

El mismo build incluye `browser_specific_settings.gecko` en el manifest y el popup usa la API `browser` (con respaldo en `chrome`) para inyectar el comando en el juego.

1. Ejecutar el build con las mismas variables que para Chrome.
2. Abrir `about:debugging#/runtime/this-firefox`, elegir **Cargar complemento temporal** y seleccionar el `manifest.json` de la salida del build.
3. Si Firefox bloquea las llamadas al API por CORS, agregar el origen `moz-extension://<uuid>` a `CORS_ALLOWED_ORIGINS` del backend. El UUID se obtiene en la consola del popup (`location.origin`); en complementos temporales puede cambiar entre sesiones.
4. El `browser_specific_settings.gecko.id` de `public/manifest.json` es `{a2de0614-5bc4-4f81-98eb-bf6823e967c5}`. Es el ID definitivo para addons.mozilla.org y no debe cambiarse después de publicado.

## Paquete de producción

Compilar con la URL HTTPS desplegada y empaquetar el contenido de la salida sin la carpeta contenedora:

```sh
VITE_COMMUNITY_BACKEND=http \
VITE_API_BASE_URL=https://haxball-kits.onrender.com \
npx vite build --outDir /tmp/haxball-kits-extension --emptyOutDir

(cd /tmp/haxball-kits-extension && zip -r /tmp/haxball-kits-0.1.0.zip .)
```

El ZIP debe tener `manifest.json` en la raíz e incluir `https://haxball-kits.onrender.com/*` en `host_permissions`. No usar un build con `http://` local para publicar.

El envío del comando dentro del juego debe validarse manualmente en Haxball; un test de mocks no confirma que la UI real del juego acepte los eventos simulados.
