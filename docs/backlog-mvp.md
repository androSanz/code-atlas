# CodeAtlas · Backlog del MVP

Consulta el [índice por etapas](README.md) para acceder a las guías de implementación y uso.

Alcance aprobado con C# excluido. CA-01 y CA-02 tienen implementación y pruebas locales. La matriz nativa de CA-01 sigue pendiente de validación. CA-03 está implementada y verificada localmente. CA-04 está implementada y verificada localmente. CA-05 está implementada y verificada localmente. CA-06 está implementada y verificada localmente. CA-07 está pendiente. La propuesta de arquitectura está en [propuesta-arquitectura-mvp.md](propuesta-arquitectura-mvp.md).

| ID | Tarea | Depende de |
| --- | --- | --- |
| CA-01 | Base Go y distribución nativa | Ninguna |
| CA-02 | Descubrimiento y lectura segura | CA-01 |
| CA-03 | Análisis y resolución TypeScript/JavaScript | CA-02 |
| CA-04 | Grafo, consultas y snapshots | CA-03 |
| CA-05 | API local y explorador web | CA-04 |
| CA-06 | Comparación y exportaciones | CA-04 |
| CA-07 | Estabilización y entrega | CA-05, CA-06 |

CA-05 y CA-06 pueden avanzar en paralelo una vez cerrado CA-04. Cada tarea requiere pruebas y revisión de sus criterios de salida.

## CA-01 · Base Go y distribución nativa

Estado: base y pruebas locales implementadas. Pendiente validar la matriz nativa de CI y los equipos de destino.

- Crear la estructura modular Go y formalizar contratos, ADR y esquemas de datos aprobados.
- Validar binding Tree-sitter y gramáticas TS/TSX y JS/JSX con CGO. Fijar versiones y documentar licencias y transitivas.
- Preparar builds y pruebas nativas para Windows x64, Linux x64 y macOS arm64/x64.
- Cierre: binarios de prueba analizan fixtures sin Internet ni compilador instalado en el equipo de destino.

## CA-02 · Descubrimiento y lectura segura

Estado: implementada y verificada localmente.

- Implementar CLI mínima, inventario TS/JS, lectura declarativa de tsconfig y package.json, exclusiones y hashes.
- Validar límites, rutas, enlaces y almacenamiento fuera de la raíz. Emitir diagnósticos de omisiones.
- Cierre: inventarios deterministas y pruebas demuestran que el árbol inspeccionado no cambia.

## CA-03 · Análisis y resolución TypeScript/JavaScript

Estado: implementada y verificada localmente. Consulta [análisis TS/JS](02-analisis/analisis-tsjs.md).

- Extraer módulos, declaraciones, imports, exports, referencias y llamadas resolubles con Tree-sitter.
- Resolver rutas relativas, index y subconjunto documentado de baseUrl/paths. Identificar dependencias externas.
- Conservar rangos, detector, certeza y motivos de referencias ambiguas o sin resolver.
- Cierre: fixtures positivos, ambiguos y con errores sintácticos producen resultados esperados.

## CA-04 · Grafo, consultas y snapshots

Estado: implementada y verificada localmente. Consulta [grafo y snapshots](03-grafo/grafo-y-snapshots.md).

- Construir grafo validado, índices, ciclos y consultas de impacto entrante con límites.
- Persistir snapshots JSON/GZIP inmutables fuera del proyecto, con escritura atómica e índice recuperable.
- Cierre: invariantes, trazabilidad, recorridos e interrupciones de escritura cubiertos por pruebas.

## CA-05 · API local y explorador web

Estado: implementada y verificada localmente. Consulta [API](05-interfaz/api.md) y [frontend](05-interfaz/frontend.md).

- Servir recursos embebidos en loopback con validación de host, origen y token de sesión.
- Implementar progreso y cancelación, búsqueda, filtros, expansión, inspector de evidencias y navegación de ciclos e impacto.
- Cierre: flujo de análisis y exploración operativo sin red, con pruebas de seguridad HTTP.

## CA-06 · Comparación y exportaciones

Estado: implementada y verificada localmente. Consulta [comparación y exportación](06-intercambio/comparacion-y-exportacion.md).

- Comparar snapshots compatibles por identidad estable y mostrar cambios de nodos, relaciones y evidencias.
- Exportar JSON, GraphML, DOT y Mermaid con escape y representación de referencias no resueltas.
- Integrar CLI y presentación de diferencias mediante API compartida con CA-05.
- Cierre: fixtures de diferencias y validadores de formatos superados.

## CA-07 · Estabilización y entrega

- Ejecutar pruebas nativas y offline, benchmarks y pruebas de recuperación.
- Documentar instalación, límites, licencias y distribución por plataforma.
- Cierre: criterios AC-01 a AC-12 aplicables al alcance TS/JS verificados y resultados documentados.
