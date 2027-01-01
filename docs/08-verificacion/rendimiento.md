# Rendimiento

## Frontend

Firefox 161, Linux x86_64, Intel i5-8250U, Node 26.13.0. Se midió desde el montaje del componente hasta que el adaptador terminó de renderizar, con animaciones desactivadas. Cinco repeticiones por combinación y tamaño, orden fijo. Las cifras son medianas en milisegundos.

| Nodos | Svelte + Cytoscape | Vue + Cytoscape | Svelte + G6 | Vue + G6 |
| --- | ---: | ---: | ---: | ---: |
| 6 | 12 | 10 | 20 | 19 |
| 100 | 35 | 27 | 68 | 64 |
| 500 | 115 | 86 | 234 | 196 |

Los datos crudos están en [datos/frontend-benchmark.json](datos/frontend-benchmark.json). El montaje incluye importaciones cuando aún no están en caché. El orden fijo y el tamaño pequeño de muestra limitan la comparación.

Un panel equivalente compilado aisladamente con npm run measure:framework produjo 34 922 bytes para Svelte y 67 722 para Vue, 13 591 y 26 569 con gzip respectivamente. Los chunks de motores fueron 452 070 bytes para Cytoscape y 1 426 230 para G6 en la compilación observada. Son cargas diferidas.

El PSS máximo muestreado de Firefox con 500 nodos fue 498 410 KiB para Svelte/Cytoscape, 500 406 para Vue/Cytoscape, 540 095 para Svelte/G6 y 533 269 para Vue/G6. Se usó un proceso Firefox nuevo por combinación. La página carga ambos frameworks y el PSS incluye el navegador completo. El muestreo puede omitir picos breves. Los valores base figuran en [datos/frontend-memory.jsonl](datos/frontend-memory.jsonl).

## Proyección

    go test ./internal/architecture -run '^$' -bench BenchmarkBuildStructural -benchmem -benchtime=3x

En el mismo equipo Linux se observaron aproximadamente 1,29 ms para 100 elementos, 10,37 ms para 1 000 y 53,38 ms para 5 000. B/op informa asignaciones acumuladas y no memoria pico. Las cifras son exploratorias. Faltan mediciones de corpus real, latencias de API y series extensas.
