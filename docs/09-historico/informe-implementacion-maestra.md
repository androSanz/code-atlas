# Informe de implementación maestra

## Estado

La implementación incorpora el frontend moderno, proyecciones revisadas, investigación, impacto y candidatos de flujo. La aceptación técnica sigue **parcial** por las verificaciones pendientes indicadas al final.

| Fase | Estado | Evidencia |
| --- | --- | --- |
| F0 | DONE | Rama y commit registrados. Se preservaron los cambios previos. |
| F1 | PARTIAL | Proyección estructural, evidencia, navegación y pruebas sobre corpus sintético. Falta corpus real autorizado y evaluación con usuarios. |
| F2 | DONE | Cuatro combinaciones comparadas en Firefox. Svelte 5 y Cytoscape integrados. Build local embebido y UI clásica conservada. |
| F3 | PARTIAL | Búsqueda con ranking explicable, contexto y caminos. Falta evaluación de relevancia con usuarios. |
| F4 | PARTIAL | Impacto por símbolo y grupo, caminos y certeza. El grupo considera hasta 32 miembros iniciales e informa truncamiento. |
| F5 | DONE | Sidecar validado, proyección de grupos aceptados, edición de sesión, importación, exportación y reconciliación explícita. |
| F6 | PARTIAL | Señales de exportación, ruta y evento, llamadas posibles, operaciones y contexto léxico. La resolución dinámica y el despacho por callbacks siguen limitados. |
| F7 | PARTIAL | Pruebas Go, race, frontend, Firefox, caché offline, builds Linux y documentación. Faltan runners nativos Windows/macOS y aislamiento de red completo. |

## Funcionamiento

CodeAtlas analiza TypeScript y JavaScript de forma estática y de solo lectura. El scanner, el parser y el resolvedor producen un grafo de símbolos y relaciones con ubicación, evidencia y certeza. Las capturas son inmutables y se almacenan fuera del proyecto analizado.

~~~mermaid
flowchart LR
  S[Scanner y análisis] --> G[Grafo y captura]
  G --> A[Proyección arquitectónica]
  N[Revisión humana] --> A
  A --> I[Investigación e impacto]
  G --> F[Flujos candidatos]
  A --> U[CLI, API e interfaz]
  I --> U
  F --> U
~~~

La proyección permite navegar grupos, relaciones agregadas y evidencias originales. La investigación localiza símbolos y explica caminos estructurales. El impacto es potencial y puede omitir dependencias dinámicas. Los flujos presentan llamadas posibles y contextos léxicos sin afirmar orden de ejecución.

Los documentos annotations-v1 mantienen raíz, fingerprint, revisión, origen y estado de revisión. Solo los grupos aceptados entran en la proyección. Las revisiones de la interfaz duran la sesión y se exportan explícitamente. La reconciliación conserva IDs conocidos y reporta referencias ausentes para revisión humana.

## Interfaz y decisiones

El explorador clásico permanece en /. El moderno está en /modern/ y el prototipo comparativo en /modern/prototype.html. Svelte 5, TypeScript, Vite y Cytoscape forman la interfaz elegida. Vue 3 y G6 se mantienen para reproducir la comparación. Los recursos compilados están embebidos en Go.

Cytoscape obtuvo menores tiempos y tamaño que G6 en los grafos sintéticos medidos. Vue mostró menores medianas de montaje. Svelte mantuvo la dirección provisional y obtuvo un componente aislado más pequeño. La muestra fue pequeña y el orden fijo. Los datos y las limitaciones se documentan en performance.md y architecture/decisions/002-frontend.md.

## Validación

- go test -count=1 ./... y go vet ./... completados con GOPROXY=off.
- Pruebas race de arquitectura, investigación, flujos, anotaciones, API y grafo completadas.
- TypeScript y svelte-check sin errores ni advertencias. Pruebas y build de Vite completados.
- Firefox verificó navegación con teclado, búsqueda, impacto, flujo, revisión y restablecimiento.
- Las cuatro combinaciones gráficas funcionaron sin infracciones CSP observadas.
- npm ci --offline funcionó con la caché preparada en Linux.
- El corpus sintético de aceptación obtuvo 6/6 llamadas de referencia y cuatro llamadas sin resolver. Este resultado cubre el alcance etiquetado del fixture.

## Límites de aceptación

La prueba de red aislada mediante unshare fue rechazada por el entorno. La política CSP y las pruebas de recursos locales aportan evidencia de ejecución local. La verificación con red completamente aislada requiere otro runner.

No se realizaron builds nativos Windows/macOS ni evaluación con usuarios o corpus real. El muestreo de memoria de Firefox incluye el navegador y ambos frameworks del prototipo. Los resultados no establecen garantías de rendimiento.

La licencia propia sigue pendiente de decisión. Los avisos disponibles de dependencias y los paquetes sin archivo de licencia incluido se inventarían en frontend/THIRD_PARTY.md y /modern/licenses.txt.

## Reproducción

Consultar architecture/frontend.md, testing.md, offline.md y architecture/api.md. La interfaz distribuida funciona sin Node. Para reconstruir sus recursos se usa npm run build desde frontend.

Los cambios se registraron en task/ca-master-implementation y se integraron localmente en stage tras las pruebas. No se publicó ninguna rama ni se creó un release.
