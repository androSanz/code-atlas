# Comparación y exportación

## CLI

```sh
go run ./cmd/codeatlas diff --store /ruta/almacen ID_ANTERIOR ID_POSTERIOR
go run ./cmd/codeatlas export --store /ruta/almacen --format graphml ID
go run ./cmd/codeatlas export --store /ruta/almacen --format mermaid --output /ruta/externa/grafo.mmd ID
```

Las opciones preceden a los identificadores. `--store` es opcional. Los formatos disponibles son `json`, `graphml`, `dot` y `mermaid`. La salida predeterminada es stdout. `--output` crea un archivo nuevo en un directorio existente fuera del proyecto y rechaza sobrescrituras. Si falla la escritura se intenta eliminar el archivo incompleto. La redirección de stdout mediante el shell queda bajo control del usuario.

La comparación usa los ID estables de nodos y relaciones. Devuelve altas, bajas y cambios con los valores anterior y posterior. Para relaciones distingue atributos y evidencias. El orden de las evidencias carece de efecto en la comparación. Los cambios de rango de un nodo cuentan como atributos. No se infieren renombrados. Las raíces distintas se rechazan salvo que se indique `--allow-different-roots`. Las capturas parciales y los cambios de configuración, analizador o gramáticas generan advertencias. Los esquemas incompatibles se rechazan.

## Formatos

JSON representa el grafo completo según [graph-v1.schema.json](../../schemas/graph-v1.schema.json). Los otros formatos incluyen nodos auxiliares para las referencias sin resolver. GraphML conserva los datos de nodos y relaciones, las evidencias y la certeza. DOT incluye evidencia en los atributos tooltip. Mermaid incluye referencias y evidencias en comentarios, junto con tipo y certeza en las etiquetas de relación. Los identificadores de dibujo se generan de forma determinista. No se necesita instalar Graphviz ni Mermaid para exportar.

El alcance de exportación es siempre el grafo completo. Los formatos de dibujo simplifican la representación. JSON conserva todos los campos y diagnósticos.

## API y explorador

La pestaña Comparar y exportar del explorador permite elegir dos capturas, comparar y seleccionar elementos para inspeccionar sus cambios. La opción de asociar raíces distintas requiere selección explícita. La descarga usa la captura seleccionada y el formato elegido.

Las rutas de API son `GET /api/v1/diff?before=ID&after=ID` y `GET /api/v1/snapshots/ID/export?format=json`. La comparación admite `allowDifferentRoots`, `offset` y `limit` entre 1 y 500. Cada una de las seis listas comparte el desplazamiento. Los totales aparecen en `nodeCounts` y `edgeCounts`; `nextOffset` vale -1 al terminar. La respuesta sigue [comparison-v1.schema.json](../../schemas/comparison-v1.schema.json).

La comparación carga y compara ambos grafos en memoria. La paginación limita la respuesta HTTP, aunque cada solicitud vuelve a calcular las diferencias. Los nombres y rutas de las exportaciones pueden contener información sensible.
