# ADR 002 · Motor de interfaz

Estado aceptado para el MVP, 2026-12-31.

Se eligen Svelte 5, TypeScript, Vite y Cytoscape. Vue 3 y G6 permanecen en la página de comparación /modern/prototype.html. El explorador clásico sigue disponible en /.

La prueba usa el mismo adaptador, datos sintéticos y cuatro combinaciones en Firefox. Cytoscape mostró menor latencia y tamaño que G6 en esta prueba. Vue fue más rápido en las medianas observadas. Svelte conserva la dirección provisional del producto y produjo un componente de referencia más pequeño. Ambos permiten controles accesibles mediante HTML.

El orden de medición fue fijo y la muestra fue pequeña. Las diferencias de framework no establecen una superioridad general. Las mediciones de memoria son PSS agregado y muestreado de Firefox, con ambos frameworks presentes en la página de comparación. Véase performance.md y los datos en architecture/frontend-benchmark.json y frontend-memory.jsonl.

La interfaz no define la semántica del grafo. El adaptador maneja renderizado y selección. Las listas HTML ofrecen una vía de navegación por teclado equivalente a la selección gráfica. La UI clásica conserva funciones adicionales de exploración de grafos y comparación de capturas.
