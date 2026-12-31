# API local y explorador

## Uso

```sh
go run ./cmd/codeatlas serve
go run ./cmd/codeatlas serve --port 8080 --store /ruta/externa/almacen
```

Abre en el navegador la URL que imprime el comando. El puerto predeterminado es elegido por el sistema. La ruta del proyecto debe ser absoluta y el almacén debe estar fuera de ella. El análisis crea un snapshot local al terminar. El botón Cancelar solicita la cancelación y el estado se actualiza por consulta periódica. Una captura parcial sigue disponible con su advertencia. Ctrl+C detiene el servidor y solicita cancelar los análisis activos.

El selector recupera snapshots existentes. Selecciona un proyecto o busca un archivo o símbolo y pulsa Expandir selección. La lista de relaciones permite inspeccionar también las referencias sin destino. El inspector muestra las ubicaciones, reglas, motivos y certeza. La vista presenta tarjetas con tipo, descripción según el tipo, ubicación y miembros cargados de clases e interfaces. Las relaciones entrantes al nodo seleccionado son verdes discontinuas. Las salientes y las demás relaciones son azules. La rueda controla el zoom y el fondo permite desplazar la vista. Los controles permiten ajustar todo el grafo o centrar la selección. Refrescar vista vuelve a consultar las expansiones del snapshot seleccionado y conserva la selección. Para obtener datos nuevos del proyecto se inicia otro análisis. Los filtros afectan las siguientes expansiones. Limpiar vista elimina los elementos ya dibujados. Los ciclos y el impacto entrante usan relaciones confirmadas por defecto. La casilla correspondiente incluye probables. Seleccionar un resultado de impacto permite inspeccionar la relación del paso.

La vista admite hasta 150 nodos y 350 relaciones. Las expansiones y búsquedas se paginan. El impacto usa profundidad 2 y límite 100 en la interfaz. Los recorridos excluyen contención por defecto, salvo que se seleccione ese tipo. Los ciclos son componentes fuertemente conexas. Las relaciones sin resolver aparecen en la lista y no forman parte de recorridos.

## API v1

Todas las rutas se encuentran bajo `/api/v1`. Las respuestas son JSON. Los errores de solicitud contienen `error`.

| Método y ruta | Parámetros |
| --- | --- |
| POST /scans | JSON con `root` absoluto |
| GET /scans/{id} | Estado, fase y snapshot al completar |
| POST /scans/{id}/cancel | Solicitud de cancelación |
| GET /snapshots | Listado y entradas dañadas |
| GET /snapshots/{id} | Resumen y diagnósticos |
| GET /snapshots/{id}/nodes | query, kind, offset, limit |
| GET /snapshots/{id}/node | id del nodo |
| GET /snapshots/{id}/edge | id de la relación |
| GET /snapshots/{id}/neighbors | node, direction, kind repetible, resolution, offset, limit |
| GET /snapshots/{id}/impact | node, direction, depth, limit, kind repetible, probable |
| GET /snapshots/{id}/cycles | kind repetible, probable, offset, limit |

La paginación de nodos y relaciones admite límites de 1 a 500. Los ciclos admiten límites de 1 a 100. La paginación y devuelve `nextOffset: -1` al finalizar. Las direcciones son `in`, `out` y `both`. El impacto admite profundidad 0 a 100 y hasta 10000 nodos. Los tipos de relación y resolución siguen el modelo de grafo. Los análisis se ejecutan de uno en uno. El historial en memoria conserva hasta 32 estados de análisis. Las fases indican progreso aproximado, sin porcentaje.

La comparación y las descargas se describen en [Comparación y exportación](comparacion-y-exportacion.md).

## Seguridad y límites

El servidor escucha exclusivamente en 127.0.0.1. Valida el encabezado Host contra la dirección exacta del listener y rechaza orígenes ajenos y solicitudes de otros sitios identificadas por Fetch Metadata. Las operaciones POST requieren Origin de la sesión y un token aleatorio en `X-CodeAtlas-Token`. El token se entrega en la página local. No se habilita CORS. Los recursos se incluyen con `embed` y se aplica una política CSP restrictiva. La API no sirve archivos arbitrarios del proyecto.

El servidor confía en los procesos locales que pueden acceder al puerto. No proporciona autenticación frente a otros usuarios o procesos del equipo. Los nombres y rutas de snapshots pueden ser sensibles. La caché de índices conserva hasta cuatro grafos en memoria. El listado valida los snapshots almacenados y puede resultar costoso con historiales grandes. La cancelación es cooperativa y puede coincidir con una publicación ya completada.

## Verificación

Las pruebas Go cubren la frontera HTTP, el inicio y cancelación, las consultas, los recursos embebidos y la preservación de fuentes. Se verificó localmente el flujo de análisis y expansión en Firefox sin interfaz. La validación nativa en Windows y macOS sigue pendiente.

## Diseño adaptable

En pantallas estrechas los controles se apilan y la búsqueda precede al grafo. La selección de un resultado centra la vista en el grafo. Las tarjetas mantienen su tamaño de lectura mediante zoom y desplazamiento. Las descripciones proceden del tipo de nodo y las ubicaciones del análisis. Los miembros visibles dependen de las relaciones de contención cargadas.

Las pruebas de geometría se pueden ejecutar durante el desarrollo con `node --test internal/webassets/diagram_test.cjs`. Node.js es opcional para estas pruebas y no es necesario para ejecutar CodeAtlas.
