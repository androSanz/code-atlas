# API local

El servidor escucha en 127.0.0.1. La interfaz se abre en la raíz /. Las rutas de la API usan /api/v1. Las respuestas de error contienen error.

## Análisis y consultas básicas

| Método y ruta | Parámetros |
| --- | --- |
| POST /scans | JSON con root absoluto |
| GET /scans/{id} | Estado, fase y captura al completar |
| POST /scans/{id}/cancel | Solicitud de cancelación |
| GET /snapshots | Capturas e incidencias de lectura |
| GET /snapshots/{id} | Resumen y diagnósticos |
| GET /snapshots/{id}/nodes | query, kind, offset, limit |
| GET /snapshots/{id}/node | id del nodo |
| GET /snapshots/{id}/edge | id de la relación |
| GET /snapshots/{id}/explore | node, depth de 1 a 8 |
| GET /snapshots/{id}/neighbors | node, direction, kind, resolution, offset, limit |
| GET /snapshots/{id}/impact | node, direction, depth, limit, kind, probable |
| GET /snapshots/{id}/cycles | kind, probable, offset, limit |

La paginación de nodos y relaciones admite límites de 1 a 500. Los ciclos admiten de 1 a 100. nextOffset vale -1 al terminar. Las direcciones son in, out y both. Los análisis se ejecutan de uno en uno y el historial en memoria conserva hasta 32 estados. La cancelación es cooperativa.

Las operaciones POST requieren Origin de la sesión y el token de la página en X-CodeAtlas-Token. El servidor valida Host y Origin y no habilita CORS. Consulta [seguridad](../08-verificacion/seguridad.md) y [comparación y exportación](../06-intercambio/comparacion-y-exportacion.md).

## Arquitectura e investigación

- GET /api/v1/snapshots/{id}/architecture?depth=2 — overview. parent selecciona un grupo, group devuelve miembros y dependency devuelve aristas contribuyentes. offset, dependencyOffset y limit controlan páginas.
- GET /api/v1/snapshots/{id}/architecture?export=json — proyección completa architecture-v1.
- GET /api/v1/snapshots/{id}/investigation?intent=impact&focus=ID — consulta con direction, depth, limit y probable. locate admite text. También admite grupos como foco de impacto.
- GET /api/v1/snapshots/{id}/flow?entry=ID — candidato estático. entries=true lista entradas candidatas por exports.
- GET /api/v1/snapshots/{id}/edge?id=ID — evidencia original.

CLI

    codeatlas architecture --depth 2 ID
    codeatlas investigate --intent locate --text Service ID
    codeatlas investigate --intent impact --focus ID_NODO ID
    codeatlas flow --entry ID_NODO ID
    codeatlas annotations --output /ruta/externa/revision.json ID
    codeatlas annotations --input /ruta/externa/revision.json ID

Los comandos escriben JSON en stdout y errores en stderr. Las opciones preceden al ID. annotations crea un archivo nuevo sin sobrescribirlo.

## Revisiones

- GET /api/v1/snapshots/{id}/annotations devuelve la revisión aplicada o un documento vacío compatible.
- POST /api/v1/snapshots/{id}/annotations valida y aplica un documento durante la sesión del servidor. Requiere el token y Origin de la sesión. La revisión debe aumentar.
- POST /api/v1/snapshots/{id}/annotations/reconcile propone una revisión para la captura actual y devuelve las referencias ausentes. La propuesta requiere revisión humana.
- POST /api/v1/snapshots/{id}/annotations/reset elimina la revisión de sesión.
- GET /api/v1/snapshots/{id}/annotations?export=json descarga la revisión aplicada.

La revisión permanece en memoria hasta reiniciar el servidor. Exportarla para conservarla. La API no escribe en el proyecto analizado.

    codeatlas architecture --annotations /ruta/revision.json ID
    codeatlas investigate --annotations /ruta/revision.json --intent impact --focus ID_NODO ID
    codeatlas annotations --reconcile --input /ruta/anterior.json --output /ruta/nueva.json ID

## Exploración de símbolos

La respuesta sigue [exploration-v1](../../schemas/exploration-v1.schema.json). Incluye el nodo central, nodos por distancia y dirección inicial, relaciones originales y sus evidencias. La búsqueda sigue contención hacia miembros y las demás relaciones en ambas direcciones. Las referencias sin destino se conservan cuando se observan dentro del alcance. La API limita la respuesta a 200 nodos y 1.000 relaciones e indica truncamiento.
