# Haxball Kits — instrucciones del proyecto

## Fuentes de verdad

- `README.md`: cómo instalar, ejecutar y verificar el monorepo.
- `frontend/docs/SPEC.md`: comportamiento y criterios de aceptación de la extensión.
- `docs/API.md`: contrato objetivo entre frontend y backend y diferencias conocidas de la implementación.
- `docs/ROADMAP.md`: chunks y decisiones pendientes hasta producción; usarlo para retomar trabajo entre sesiones.
- Para cambios de frontend, leer también `frontend/.github/copilot-instructions.md`; contiene convenciones específicas de esa capa.
- Si estas fuentes se contradicen o falta una decisión que afecte datos, seguridad o compatibilidad, señalar la contradicción y consultar antes de elegir.

## Prioridades de trabajo

1. Correctitud y protección de datos.
2. Código legible, directo y consistente con los patrones existentes.
3. Cambios pequeños y verificables; no introducir abstracciones, dependencias o funcionalidades fuera del alcance sin acordarlo.

Trabajar en chunks revisables: un resultado observable por chunk, alcance y exclusiones explícitos, pruebas del comportamiento afectado y resumen del diff. No combinar una feature con limpieza general. Antes de editar, revisar `git status` y preservar cambios que no sean parte de la tarea. No delegar trabajo a subagentes salvo que el usuario lo pida.

Al completar cada chunk: correr las verificaciones, revisar y resumir el diff, crear una rama desde `main`, hacer commit solo de los archivos del chunk, pushear esa rama y abrir una PR contra `main`. No incluir cambios preexistentes o ajenos y no mergear la PR: el usuario la revisa y la mergea. Tras el merge, sincronizar `main` antes de iniciar el siguiente chunk. Si una tarea amerita otra estrategia, sugerirla antes. Si no se puede crear la PR con las herramientas disponibles, no afirmar que está abierta: pushear la rama y entregar el enlace de comparación para crearla. Si el remoto, el alcance del commit o el estado de la rama no están claros, detenerse y consultar. Si las verificaciones fallan, no marcar el chunk como completo ni commitear/pushear hasta resolverlo o acordar explícitamente una excepción.

## Arquitectura

- Frontend: respetar las capas `domain` → `application` → `infrastructure` y `ui`; `composition.ts` selecciona adaptadores. La UI no importa infraestructura y el dominio permanece puro.
- Backend: handlers HTTP dependen de interfaces de repositorio; el dominio no conoce HTTP ni almacenamiento. Mantener DTOs de API separados de las entidades internas.
- El contrato de `docs/API.md` debe mantenerse alineado con ambas implementaciones y sus pruebas.
- Nunca devolver ni registrar tokens de propietario o sus hashes. Los secretos de configuración no se agregan al repositorio; las variables `VITE_*` se incorporan al bundle y no son secretas.
- No considerar el backend listo para producción mientras use almacenamiento efímero o falten las comprobaciones del checklist de `docs/API.md`.

## Verificación

Ejecutar desde el directorio correspondiente:

- Frontend (`frontend/`): `npm test`, `npm run typecheck`, `npm run lint` y build cuando corresponda.
- Backend (`backend/`): `go test ./...`; ejecutar `gofmt` sobre archivos Go modificados.
- Verificar las pruebas específicas del cambio, revisar el diff y reportar advertencias o verificaciones manuales pendientes. No afirmar que un flujo del navegador/Haxball fue verificado si solo se probaron adaptadores o mocks.

`frontend/dist/` está versionado y se genera desde el frontend. No editarlo a mano ni sobrescribirlo de manera incidental; para validar un build, usar una salida temporal o informar antes si el build va a modificar artefactos versionados.
