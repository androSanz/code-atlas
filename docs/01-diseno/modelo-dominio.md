# Modelo y procedencia

graph-v1 contiene Node, Edge y Evidence. Module identifica un módulo de código por archivo. Los estados confirmed, probable y unresolved describen resolución estática. Una referencia sin destino conserva su evidencia. El campo opcional context de Evidence registra rangos de sintaxis léxica alrededor de llamadas, como ramas y await.

architecture-v1 deriva grupos estructurales y dependencias de IDs originales. Los grupos revisados aceptados se añaden como una proyección independiente con múltiples padres y pertenencias. La aceptación conserva el origen y la certeza de las relaciones. El fingerprint ordena los datos antes de calcular SHA-256.

investigation-v1 devuelve caminos elegidos y confianza conservadora. La búsqueda prioriza nombre exacto, nombre cualificado y prefijo. Una consulta de grupo considera hasta 32 miembros iniciales y declara truncamiento.

flows-v1 devuelve STATIC_FLOW_CANDIDATE, operaciones y contextos léxicos. La detección de rutas y eventos es una señal candidata. Los callbacks, la inyección y el despacho dinámico pueden quedar sin resolver. Las relaciones CALLS no representan orden temporal.

annotations-v1 identifica raíz, fingerprint, revisión, grupos, padres, miembros, origen y estado de revisión. Admite hasta 512 grupos, 16 padres por grupo, 16 384 pertenencias y 32 grupos por nodo. La reconciliación conserva IDs conocidos, informa los ausentes y solicita revisión de grupos aceptados cuando cambia el fingerprint. Los snapshots permanecen inmutables.
