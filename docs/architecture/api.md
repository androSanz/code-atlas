# Consultas

Se conservan las rutas existentes bajo /api/v1. El servidor valida Host y Origin y protege operaciones de escritura con token.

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
