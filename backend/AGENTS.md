# Backend — instrucciones

Leer primero `../AGENTS.md` y `../docs/API.md`. El frontend y el backend deben compartir ese contrato; si se necesita cambiarlo, actualizar la documentación y las pruebas como parte del mismo chunk.

## Diseño

- Mantener la lógica de dominio independiente de HTTP y del almacenamiento.
- Los handlers dependen de `repository.ShirtRepository`; las implementaciones deben cumplir la suite de contrato reutilizable.
- Usar DTOs explícitos para request/response. La respuesta pública nunca contiene `OwnerTokenHash` ni el token de propietario, excepto el token en claro en la respuesta exitosa de creación.
- Mantener el hash del token en el servidor; comparar en tiempo constante y no incluir credenciales en logs ni errores.
- PostgreSQL es la base seleccionada para producción. No cambiar de DB ni añadir dependencias de producción fuera del alcance acordado para el chunk. Definir migraciones, backups y despliegue antes de producción. El repositorio en memoria solo sirve para desarrollo/pruebas.

## Cambios y pruebas

- Agregar o adaptar pruebas con `httptest` para cada comportamiento HTTP y pruebas de contrato para cada repositorio.
- Desde `backend/`: `go test ./...`.
- Aplicar `gofmt` a los archivos Go modificados.
- Los errores internos deben registrarse de forma segura en servidor y responder con un mensaje genérico, sin filtrar detalles.
- No considerar CORS, persistencia, configuración o despliegue como resueltos por el solo hecho de que los tests unitarios pasen; verificar el checklist de `../docs/API.md`.
