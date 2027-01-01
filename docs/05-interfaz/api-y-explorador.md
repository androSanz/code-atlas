# API local y explorador

## Uso

```sh
go run ./cmd/codeatlas serve
go run ./cmd/codeatlas serve --port 8080 --store /ruta/externa/almacen
```

Abre en el navegador la URL que imprime el comando. El puerto predeterminado es elegido por el sistema. La ruta del proyecto debe ser absoluta y el almacén debe estar fuera de ella. El análisis crea un snapshot local al terminar. El botón Cancelar solicita la cancelación y el estado se actualiza por consulta periódica. Una captura parcial sigue disponible con su advertencia. Ctrl+C detiene el servidor y solicita cancelar los análisis activos.

El selector recupera capturas existentes. En Arquitectura se puede ajustar la profundidad, entrar en grupos y seleccionar dependencias para consultar sus relaciones originales. El grafo y las listas permiten seleccionar elementos. El detalle muestra evidencia y certeza.

Investigación e impacto permite localizar símbolos y recorrer dependencias potenciales. Flujos candidatos muestra llamadas y huecos. Revisiones permite editar grupos durante la sesión. Comparar y exportar ofrece diferencias paginadas y descargas. Los resultados truncados se indican en cada vista.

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

La comparación y las descargas se describen en [Comparación y exportación](../06-intercambio/comparacion-y-exportacion.md).

## Seguridad y límites

El servidor escucha exclusivamente en 127.0.0.1. Valida el encabezado Host contra la dirección exacta del listener y rechaza orígenes ajenos y solicitudes de otros sitios identificadas por Fetch Metadata. Las operaciones POST requieren Origin de la sesión y un token aleatorio en `X-CodeAtlas-Token`. El token se entrega en la página local. No se habilita CORS. Los recursos se incluyen con `embed` y se aplica una política CSP restrictiva. La API no sirve archivos arbitrarios del proyecto.

El servidor confía en los procesos locales que pueden acceder al puerto. No proporciona autenticación frente a otros usuarios o procesos del equipo. Los nombres y rutas de snapshots pueden ser sensibles. La caché de índices conserva hasta cuatro grafos en memoria. El listado valida los snapshots almacenados y puede resultar costoso con historiales grandes. La cancelación es cooperativa y puede coincidir con una publicación ya completada.

## Verificación

Las pruebas Go cubren la frontera HTTP, el inicio y cancelación, las consultas, los recursos embebidos y la preservación de fuentes. Se verificó localmente el flujo de análisis y expansión en Firefox sin interfaz. La validación nativa en Windows y macOS sigue pendiente.
