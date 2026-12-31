# Backups y recuperación

## Responsabilidad

El responsable de mantener las copias y decidir una restauración es el dueño del proyecto (Federico Barberon). El agente puede asistir con los comandos y verificaciones, pero nunca debe imprimir la connection string ni el contenido del dump.

- Base: PostgreSQL 18 en Neon, proyecto `haxball-kits`, branch `production`, base `haxball-kits-db`.
- El dump contiene las tablas `schema_migrations` y `shirts`, incluido `owner_token_hash`. **Tratarlo como secreto**: no commitearlo, no pegarlo en el chat, no subirlo a un lugar público y borrarlo del disco local después de guardarlo en un lugar privado.
- Neon Free no garantiza retención de backups. Al 2026-12-31 el proyecto tenía `history_retention_seconds=21600` (6 horas de historial), así que no debe usarse como única estrategia de recuperación.
- Frecuencia recomendada: antes de cada release o migración y, si hay actividad, al menos una vez por mes. Conservar una copia reciente y una anterior en almacenamiento privado fuera del repositorio.

## Hacer un backup

Se necesita `pg_dump` de PostgreSQL **18** o compatible con el servidor (Neon usa PostgreSQL 18). No usar un cliente más viejo.

```sh
umask 077
mkdir -p "$HOME/haxball-kits-backups"
chmod 700 "$HOME/haxball-kits-backups"

# Pegar la connection string de Neon sin que quede en el historial ni se muestre.
read -rs DATABASE_URL
export DATABASE_URL

pg_dump "$DATABASE_URL" \
  --format=plain \
  --no-owner \
  --no-privileges \
  --file="$HOME/haxball-kits-backups/haxball-kits-$(date -u +%Y%m%dT%H%M%SZ).sql"

unset DATABASE_URL
```

Verificar que el archivo exista, no esté vacío y tenga permisos `600` (sin mostrar su contenido). Copiarlo a un lugar privado y, si ya está a salvo, borrar la copia temporal local. No usar `--clean` en el backup: la restauración se hace sobre una base vacía para evitar borrar datos por accidente.

## Restaurar y verificar

Nunca restaurar directamente sobre producción sin antes detener las escrituras y confirmar el destino. Para una prueba o recuperación:

1. Crear una base PostgreSQL 18 vacía (una branch nueva de Neon o una instancia local temporal) con un usuario que pueda crear tablas.
2. Restaurar el dump con `ON_ERROR_STOP`:

   ```sh
   umask 077
   read -rs RESTORE_DATABASE_URL
   export RESTORE_DATABASE_URL

   psql "$RESTORE_DATABASE_URL" -v ON_ERROR_STOP=1 -f /ruta/al/backup.sql

   unset RESTORE_DATABASE_URL
   ```

3. Verificar que las migraciones y los datos públicos coincidan con lo esperado, sin imprimir tokens ni hashes:

   ```sh
   read -rs RESTORE_DATABASE_URL
   export RESTORE_DATABASE_URL

   psql "$RESTORE_DATABASE_URL" -Atc "SELECT version || '|' || name FROM schema_migrations ORDER BY version; SELECT COUNT(*) FROM shirts;"
   psql "$RESTORE_DATABASE_URL" -Atc "SELECT id, name, angle, text_color, colors, created_at FROM shirts ORDER BY created_at DESC, id;"

   unset RESTORE_DATABASE_URL
   ```

4. Opcional pero recomendado: levantar el backend apuntando a la base restaurada y comprobar `/healthz` (`204`), `GET /shirts` y los headers `Cache-Control: no-store` y `X-Content-Type-Options: nosniff`. No ejecutar las pruebas de integración (`TEST_DATABASE_URL`) contra una base con datos reales.

5. Si se recupera producción, actualizar `DATABASE_URL` en Render con la base restaurada, redeployar y repetir un smoke test (health check, listar, publicar y borrar una camiseta de prueba). Confirmar después que Render está usando la base nueva.

## Última verificación

El 2026-12-31 se hizo un `pg_dump` del branch `production` con PostgreSQL 18.7 y se restauró en una instancia local temporal de PostgreSQL 18 (sin tocar Neon):

- El dump pesó 3104 bytes e incluyó `schema_migrations` (2 migraciones) y `shirts` (1 fila de prueba).
- La restauración conservó las 2 migraciones, la fila con sus campos públicos y el mismo `createdAt`.
- El backend actual arrancó contra la base restaurada: `/healthz` respondió `204`, `GET /shirts` devolvió la camiseta esperada con `Cache-Control: no-store` y `X-Content-Type-Options: nosniff`, y un `POST`/`DELETE` de humo funcionó sobre la copia.
- La copia local y la instancia temporal se borraron al terminar.
