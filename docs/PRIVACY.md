# Política de privacidad de Haxball Kits

Última actualización: 31 de diciembre de 2026.

Haxball Kits es una extensión de navegador para Chrome y Firefox que permite crear, guardar y aplicar configuraciones de colores (camisetas) para equipos de Haxball y, opcionalmente, compartirlas mediante un catálogo comunitario.

## Responsable y contacto

Federico Joaquín Barberón — `jfedericobarberonj@gmail.com`

## Datos que se guardan localmente

La extensión guarda en el almacenamiento local del navegador (`localStorage`):

- Las camisetas propias: identificador, nombre, ángulo, colores, color de texto, fecha de creación, estado de publicación y, si la camiseta fue publicada, el token de autoría devuelto por la comunidad.
- Los favoritos: una copia de los datos públicos de las camisetas marcadas como favoritas.

Estos datos permanecen en el navegador y no se envían al servidor salvo que el usuario publique una camiseta en la comunidad. No se requiere crear una cuenta ni iniciar sesión.

La extensión no recopila nombres, direcciones de correo, ubicación, historial de navegación, contactos ni datos de salud o financieros. Tampoco utiliza analítica, publicidad ni cookies de seguimiento.

## Datos de la comunidad

Cuando el usuario publica una camiseta, la extensión envía a `https://haxball-kits.onrender.com` los datos públicos de la camiseta: identificador, nombre, ángulo, color de texto, colores y fecha de creación. Esos datos se muestran públicamente en la pestaña Comunidad.

El servidor devuelve un token de autoría aleatorio que permite borrar la propia camiseta. La extensión lo guarda localmente y solo lo envía al solicitar el borrado. El servidor guarda únicamente un hash del token, no el token original, y nunca lo muestra en las respuestas públicas.

Para limitar publicaciones abusivas, el servidor procesa la dirección IP de forma temporal en memoria; no la persiste para crear perfiles. El proveedor de alojamiento (Render) y la base de datos (Neon) pueden generar registros técnicos estándar, como dirección IP, fecha y hora o agente de usuario, sujetos a sus propias políticas de retención.

## Permisos de la extensión

- `scripting` y acceso a `*://*.haxball.com/*`: se usan únicamente cuando el usuario elige aplicar una camiseta, para localizar el campo de chat de Haxball en la pestaña activa, escribir el comando `/colors` correspondiente y simular el envío. La extensión no lee ni modifica otro contenido de la página.
- Acceso a `https://haxball-kits.onrender.com/*`: se usa para listar las camisetas públicas de la comunidad y para publicar o borrar las camisetas propias.

## Conservación y eliminación

- Las camisetas propias y los favoritos permanecen en el navegador hasta que el usuario los borra, limpia los datos de la extensión o la desinstala.
- Al borrar una camiseta propia que fue publicada, la extensión primero solicita eliminarla de la comunidad. Si esa operación falla, no borra la camiseta localmente y muestra un error para que el usuario pueda reintentar.
- Para solicitar la eliminación de una camiseta publicada en la comunidad o hacer consultas sobre privacidad, escribir a `jfedericobarberonj@gmail.com` indicando el nombre o identificador de la camiseta.

## Terceros y venta de datos

No se venden datos ni se comparten con terceros con fines publicitarios o ajenos al funcionamiento del servicio. Render y Neon actúan como proveedores de infraestructura para alojar la API y la base de datos.

## Cambios en esta política

Esta política puede actualizarse para reflejar cambios en la extensión o en el servicio. La fecha de última actualización figura al comienzo del documento.
