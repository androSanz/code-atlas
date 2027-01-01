# Arquitectura

CodeAtlas es un monolito modular Go con interfaz web local embebida.

~~~mermaid
flowchart TD
  S[scanner y projectconfig] --> A[syntax y analyzer]
  A --> G[domain y graph]
  G --> V[snapshot y storage]
  V --> P[architecture]
  N[annotations] --> P
  P --> Q[investigation e impact]
  V --> F[flows candidatos]
  P --> L[CLI y API]
  Q --> L
  F --> L
  L --> U[UI local y adaptador gráfico]
~~~

El grafo base conserva hechos y evidencias. Las proyecciones se calculan sobre capturas validadas. La arquitectura agrega relaciones estructurales y revisiones aceptadas. La investigación utiliza el índice del grafo. Los candidatos de flujo conservan llamadas, contextos léxicos y huecos.

La interfaz moderna usa Svelte y Cytoscape. El adaptador mantiene separado el motor gráfico. Vue y G6 se conservan para comparación. El explorador clásico sigue disponible.

## Límites

El análisis es estático. La resolución de callbacks, inyección, eventos y despacho dinámico es parcial. La pertenencia manual puede ser múltiple y requiere revisión. Las capturas del proyecto permanecen inmutables.
