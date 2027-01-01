# Investigación, impacto y revisiones

Esta etapa consume [capturas validadas](../03-grafo/grafo-y-snapshots.md). Las consultas conservan la evidencia y la certeza del grafo. Los caminos de impacto expresan dependencias estáticas potenciales. Los flujos candidatos pueden contener huecos y contextos léxicos sin establecer un orden de ejecución.

## Localizar y seguir dependencias

```sh
go run ./cmd/codeatlas investigate --intent locate --text handle ID_CAPTURA
go run ./cmd/codeatlas investigate --intent impact --focus ID_NODO --direction in --depth 2 ID_CAPTURA
go run ./cmd/codeatlas flow --entry ID_NODO ID_CAPTURA
```

Sustituir los identificadores por los de la captura y el símbolo. Las opciones preceden al identificador de captura. La dirección admite in, out y both. La opción --probable incluye relaciones probables. Los límites y la profundidad controlan el alcance de las consultas. Revisar los indicadores de truncamiento y las referencias sin resolver.

## Revisiones humanas

En la interfaz, seleccionar un símbolo y abrir Revisiones para crear un grupo, añadir miembros y registrar el motivo. Aplicar el borrador y exportar el JSON para conservarlo. Las revisiones aplicadas duran la sesión del servidor. La reconciliación propone asociaciones para revisión humana.

```sh
go run ./cmd/codeatlas annotations --output /ruta/externa/revision.json ID_CAPTURA
go run ./cmd/codeatlas annotations --input /ruta/externa/revision.json ID_CAPTURA
go run ./cmd/codeatlas annotations --reconcile --input /ruta/externa/revision.json ID_NUEVO
```

El documento sigue [annotations-v1](../../schemas/annotations-v1.schema.json). Las revisiones aceptadas pueden incorporarse a la proyección y a la investigación mediante --annotations. Para rutas HTTP consultar la [guía de API](../05-interfaz/api.md).
