# Proyección arquitectónica estructural

La proyección deriva grupos de una captura snapshot-v1 validada. No modifica el grafo ni vuelve a leer el proyecto. Module conserva su significado de módulo de código por archivo. Los grupos representan directorios, sin atribuirles responsabilidades de negocio.

## Regla directories-v1

La raíz contiene grupos de directorios relativos hasta la profundidad configurada, de 1 a 8, con valor inicial 2. Los archivos más profundos pertenecen al último directorio representado. Los archivos de raíz pertenecen a Archivos raíz. La pertenencia directa se registra para archivos y proyectos. Los símbolos se relacionan mediante su ruta y la contención original. Los proyectos se asocian al directorio de su marcador o al ancestro disponible. Sin manifiesto se conserva la raíz estructural. Los elementos sin ruta asignable quedan sin clasificar.

La agregación incluye IMPORTS, CALLS, REFERENCES, IMPLEMENTS, EXTENDS, PROJECT_REFERENCES y DEPENDS_ON. CONTAINS se usa para navegación. Las aristas conservan sus IDs y se cuentan por tipo y resolución. Las referencias sin destino y las dependencias externas se distinguen de las relaciones internas. Los ciclos agregados pueden surgir de la agrupación y no prueban recursión en el código.

El fingerprint usa SHA-256 sobre el grafo serializado con nodos, aristas, evidencias y diagnósticos ordenados. Los IDs de grupo dependen de la regla y la ruta relativa. Cambiar rutas puede cambiar IDs. La identidad de proyección incluye fingerprint y opciones. La versión de esquema es architecture-v1. El presupuesto de contribuciones es un millón. Si se alcanza, truncated indica pérdida de cobertura. Las proyecciones se recalculan y no se guardan en la captura.

## CLI

    codeatlas architecture --store /ruta/almacen --depth 2 ID

La salida JSON incluye grupos, pertenencias, dependencias, contribuciones, ciclos y diagnósticos. Las opciones preceden al ID. Se puede omitir --store para usar el almacén local predeterminado. Redirigir la salida fuera del proyecto analizado.

## API local

Todas las rutas conservan las protecciones del servidor local.

- GET /api/v1/snapshots/{id}/architecture?depth=2 devuelve la vista raíz.
- parent selecciona el grupo desde el que se consulta.
- depth limita la profundidad estructural de la proyección. levels indica cuántos niveles de descendientes mostrar desde parent, de 1 a 8. Su valor predeterminado es 1.
- La interfaz calcula la proyección estructural hasta profundidad 8 y solicita los niveles seleccionados desde el grupo centrado. La interfaz solicita los niveles seleccionados y representa la jerarquía con líneas discontinuas. Las flechas continuas corresponden a dependencias con evidencia.
- group devuelve pertenencias directas de un grupo.
- dependency identifica una relación agregada de la vista parent y devuelve sus edgeIds.
- offset y limit paginan grupos o detalles. dependencyOffset pagina relaciones. limit admite 1 a 500.
- nextGroupOffset, nextDependencyOffset y nextOffset indican la página siguiente o -1.
- export=json devuelve la proyección completa versionada.
- GET /api/v1/snapshots/{id}/edge?id=ID recupera la evidencia original.

La interfaz permite volver a la vista raíz y navegar por grupos. La lista del grafo de símbolos sigue disponible para explorar archivos y evidencias.

## Alcance y límites

Las relaciones agregadas expresan dependencias estáticas posibles. Los ciclos se calculan sobre grupos. Las referencias probables mantienen su estado. La regla inicial asigna un grupo directo por archivo, mientras que el agregador admite múltiples pertenencias y deduplica por pareja y arista. Las revisiones humanas aceptadas se incorporan mediante sidecar. Los flujos disponibles son candidatos estáticos con evidencia y huecos.

El análisis del proyecto permanece de solo lectura. Las proyecciones no necesitan acceso a fuentes ni servicios remotos. Las capturas y exportaciones contienen nombres y rutas potencialmente sensibles.
