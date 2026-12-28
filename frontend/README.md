# Haxball Kits — frontend

Cliente React/TypeScript de la extensión de Chrome. La especificación funcional está en [`docs/SPEC.md`](docs/SPEC.md); las reglas compartidas del repo están en [`../AGENTS.md`](../AGENTS.md) y el contrato HTTP en [`../docs/API.md`](../docs/API.md).

## Desarrollo

```sh
npm ci
npm run dev
```

Por defecto se usa `MockCommunityService`, sin backend. Para el adaptador HTTP, configurar `VITE_COMMUNITY_BACKEND=http` y `VITE_API_BASE_URL`; ver [`.env.example`](.env.example). Las variables `VITE_*` quedan visibles en el bundle: no guardar secretos ahí.

## Checks

```sh
npm test
npm run typecheck
npm run lint
npm run build
```

`npm run build` genera `dist/`. El directorio `dist` está versionado en este repo; revisar el diff antes de conservar cambios generados.

## Cargar en Chrome

1. Ejecutar el build.
2. Abrir `chrome://extensions` y habilitar modo desarrollador.
3. Seleccionar **Cargar descomprimida** y elegir `dist/`.

El envío del comando dentro del juego debe validarse manualmente en Haxball; un test de mocks no confirma que la UI real del juego acepte los eventos simulados.
