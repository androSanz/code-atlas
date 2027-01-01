# CODEX_BRIDGE — CodeAtlas

protocol: CODEATLAS_BRIDGE/1.0

## Rondas

### CHATGPT_TO_CODEX — CA-RESEARCH-001

```yaml
protocol: CODEATLAS_BRIDGE/1.0
request_id: CA-RESEARCH-001
phase: RESEARCH
goal: Inspeccionar CodeAtlas y contrastar el estado real con la visión de producto de la guía.
inspect:
- 'Repositorio completo: estructura, arquitectura, pruebas y documentación.'
- Capacidades B-01 a B-17 de la guía.
- Modelo de símbolos, relaciones, evidencias, grafo, snapshots, API y UI.
- Viabilidad de arquitectura, flujos, investigación selectiva e impacto.
constraints:
- Go como base preferida; no migrar lenguaje sin justificación.
- Offline-first, multiplataforma, eficiencia y dependencias mínimas.
- Análisis estático y de solo lectura del proyecto objetivo.
- Preservar snapshots, CLI, API y exportadores existentes.
do_not:
- No implementar funcionalidades ni modificar código/configuración.
- No instalar ni actualizar dependencias.
- No realizar operaciones destructivas de Git.
expected_output:
- CODEX_TO_CHATGPT completo en este archivo.
- Matriz de capacidades y diferencias con evidencias.
- Recomendación de siguiente fase, sin empezar a implementarla.
```

### CODEX_TO_CHATGPT — CA-RESEARCH-001

```yaml
protocol: CODEATLAS_BRIDGE/1.0
request_id: CA-RESEARCH-001
status: DONE
repository:
  root: /home/andro/Desarrollo/Proyectos/Multiplatform/code-atlas
  branch: stage
  commit: 6a1d71cd9ea3c78d7d93f7c0c2b36bda86299f76
  worktree_before: clean
  worktree_after: Solo ?? CODEX_BRIDGE.md; archivos rastreados sin cambios
  preexisting_changes_preserved: true
  submodules: git submodule status sin entradas
baseline:
  report_available: true
  report_path: docs/informe-codeatlas.md
  verified_claims: 14
  unverified_claims: 3
  conflicts: 1
  count_basis: 14 capacidades IMPLEMENTED y 3 PARTIAL de las 17. conflicts cuenta la discrepancia de documentación
    desactualizada sobre snapshots, no una capacidad adicional.
  notes:
  - La base funcional del informe coincide con el código en el alcance descrito.
  - La guía original conserva secciones de planificación y docs/analisis-tsjs.md aún dice que snapshots y consultas
    son posteriores. Los módulos actuales ya los implementan.
  - No se validó distribución en otros sistemas ni escala de producción.
  - El informe fue leído como afirmación y contrastado con implementación y pruebas.
inventory:
  language: Go 1.25 declarado; HTML/CSS/JavaScript para UI; analizador TS/JS
  architecture_style: Monolito modular con API loopback y CLI
  modules:
  - path: cmd/codeatlas
    role: CLI, comandos scan/analyze/snapshot/query/cycles/search/inspect/serve/diff/export/doctor
  - path: internal/scanner
    role: Recorrido seguro, límites, inventario y hashes
  - path: internal/projectconfig
    role: Lectura declarativa JSON/JSONC
  - path: internal/syntax
    role: Tree-sitter, gramáticas y vida de recursos nativos
  - path: internal/analyzer
    role: Extracción sintáctica, ámbitos, imports, proyectos y resolución conservadora
  - path: internal/domain
    role: Nodos, aristas, rangos, evidencia e identificadores
  - path: internal/graph
    role: Validación, índices, vecindad, búsqueda, impacto y ciclos
  - path: internal/snapshot
    role: Metadatos y validación de capturas
  - path: internal/storage
    role: Persistencia local comprimida y publicación atómica
  - path: internal/diff
    role: Comparación por identidad y evidencias
  - path: internal/exporter
    role: Serialización y salida de archivos protegida
  - path: internal/application
    role: Orquestación de captura y progreso
  - path: internal/api
    role: HTTP local, sesiones, trabajos y consultas
  - path: internal/webassets
    role: HTML/CSS/JS/SVG embebidos e interacción
  - path: schemas
    role: Contratos JSON versionados
  - path: fixtures/tsjs
    role: Ejemplos de fuentes TS/JS
  - path: .github/workflows/ci.yml
    role: Matriz de CI nativa configurada
  - path: third_party/licenses
    role: Avisos de dependencias incorporadas
  runtime:
    go_mod: go 1.25.0
    observed_go: go1.27.5-X:nodwarf5 linux/amd64
    node: v26.13.0 para prueba JS
    dependencies:
    - go-tree-sitter v0.25.0
    - tree-sitter-typescript v0.23.2
    - tree-sitter-javascript v0.23.1
    - go-pointer v0.0.1 indirecta
    license: Avisos MIT de terceros en third_party/licenses; licencia propia sin localizar.
  analysis_flow:
  - cmd/codeatlas/scan.go runScan o API startScan
  - application.CaptureWithProgress valida destino y llama scanner.Discover
  - analyzer.Analyze relee hashes con scanner.ReadVerified y llama extract
  - syntax.WithTree entrega nodos a extractor.walk; resolve enlaza referencias
  - graph.New valida índices durante snapshot.New; storage.Save publica
  - API y CLI consultan graph.Index; app.js consume API local
  analysis_limits:
    calls: Los callbacks anónimos pueden atribuir referencias al propietario léxico. No se infiere su invocación
      por un framework. this puede ser probable. async/await no genera un modelo de orden temporal.
    framework: No se encontraron detectores específicos de rutas, eventos o inyección. Los identificadores y nombres
      pueden servir como candidatos revisables.
    control: El árbol se recorre durante extracción pero no se persisten bloques básicos, condiciones, definiciones/uso
      ni dependencias de datos. No hay slicing formal.
    measurement: No se ejecutó un benchmark ni se midió precisión de resolución sobre un corpus anotado.
  model:
    entities: 'Node: ID, Kind, Name, QualifiedName, Language, Path, Range. Project, Module, File, Class, Interface,
      Method, Function, Property, Variable, Type, Enum, ExternalDependency.'
    relations: CONTAINS, IMPORTS, EXPORTS, REFERENCES, CALLS, IMPLEMENTS, EXTENDS, PROJECT_REFERENCES, DEPENDS_ON.
    evidence: Path, Range en bytes UTF-8 y líneas/columnas desde 1, Detector, RuleVersion, Basis y Reason.
    identity: SHA-256 de clave versionada. Cambios de ruta o nombre pueden cambiar ID. Duplicados usan ordinal.
    grouping: Module equivale a archivo de módulo; Project por marcador de directorio. No hay Component ni pertenencia
      lógica múltiple explícita.
    certainty: confirmed/high, probable/medium o low, unresolved/unknown sin destino. La pertenencia a proyecto
      es inferida. No existe estado de confirmación humana.
    persistence: snapshot-v1 contiene grafo, inventario, rutas, hashes, opciones y versiones; no guarda fuentes
      ni anotaciones UI.
capabilities:
- id: B-01
  name: Descubrimiento TS/JS
  observed_status: IMPLEMENTED
  behavior: Inventario ordenado de fuentes y configuraciones con hashes y exclusiones.
  evidence:
  - path: internal/scanner/scan.go
    observation: Recorre con os.Root y clasifica extensiones; registra omisiones.
    symbol: func Discover
    lines: '30'
    test: TestDiscoverDeterministicAndReadOnly
  limitations:
  - Los límites o errores producen inventario parcial.
  confidence: HIGH
  product_relevance: Conservar como base de extracción.
- id: B-02
  name: Declaraciones
  observed_status: IMPLEMENTED
  behavior: Extrae clases, interfaces, funciones, métodos, propiedades, tipos, enums y variables simples.
  evidence:
  - path: internal/analyzer/extract.go
    observation: Visita nodos sintácticos y crea declaraciones.
    symbol: func (e *extractor) walk
    lines: '208'
    test: TestAnalyzeModulesSymbolsAndEvidence
  limitations:
  - Patrones y expresiones anónimas no siempre tienen identidad propia.
  confidence: HIGH
- id: B-03
  name: Imports, exports y dependencias
  observed_status: PARTIAL
  behavior: Resuelve ESM, CommonJS sencillo, rutas relativas, index y alias simples; lee dependencias declaradas.
  evidence:
  - path: internal/analyzer/resolve.go
    observation: Aplica reglas estáticas de módulos.
    symbol: func (r *resolver) moduleTarget
    lines: '423'
    test: TestAmbiguousExtensionAndUnknownStar
  - path: internal/analyzer/imports.go
    observation: Extrae exports y reexports.
    symbol: func (e *extractor) exportStatement
    lines: '128'
    test: TestCommonJSAndConservativeBindings
  limitations:
  - No evalúa extends de tsconfig ni package exports condicionales; no reproduce toda la resolución de Node.
  confidence: HIGH
- id: B-04
  name: Llamadas resolubles
  observed_status: PARTIAL
  behavior: Extrae CALLS para invocaciones y constructores; enlaza declaraciones únicas dentro de reglas admitidas.
  evidence:
  - path: internal/analyzer/imports.go
    observation: Identifica llamadas y receptores dinámicos.
    symbol: func (e *extractor) call
    lines: '214'
  - path: internal/analyzer/resolve.go
    observation: Distingue destinos únicos, this probable y referencias sin resolver.
    symbol: func (r *resolver) resolve
    lines: '191'
    test: TestUncertainAndShadowedReferences
  limitations:
  - Sin inferencia completa de tipos, despacho polimórfico, inyección o callbacks indirectos. No hay medición de
    precisión representativa.
  confidence: HIGH
- id: B-05
  name: Grafo
  observed_status: IMPLEMENTED
  behavior: Nodos tipados y aristas con evidencia, resolución y confianza; índice de adyacencia validado.
  evidence:
  - path: internal/domain/graph.go
    observation: Modelo portable serializable.
    symbol: type Graph struct
    lines: '58'
  - path: internal/graph/index.go
    observation: Valida extremos, tipos y evidencia.
    symbol: func New
    lines: '56'
    test: TestIndexValidationAndIsolation
  limitations:
  - Module representa un archivo de código, no un módulo arquitectónico.
  confidence: HIGH
- id: B-06
  name: Visualización interactiva
  observed_status: IMPLEMENTED
  behavior: Explorador SVG con selección, expansión, zoom, desplazamiento y límites.
  evidence:
  - path: internal/webassets/files/app.js
    observation: Limita vista a 150 nodos y 350 relaciones.
    symbol: function mergeNeighbors
    lines: '103'
  - path: internal/webassets/files/diagram.js
    observation: Calcula geometría del diagrama.
    symbol: function
    lines: '18'
    test: node --test internal/webassets/diagram_test.cjs
  limitations:
  - Vista inicial orientada a búsqueda de Project y selección manual; no hay resumen arquitectónico automático.
  confidence: HIGH
- id: B-07
  name: Búsqueda y filtros
  observed_status: IMPLEMENTED
  behavior: Búsqueda paginada por nombre y tipo; vecindad filtrable.
  evidence:
  - path: internal/graph/index.go
    observation: Busca nodos por tipo.
    symbol: func (i *Index) SearchKind
    lines: '186'
    test: TestSearchPagination
  - path: internal/webassets/files/app.js
    observation: Consume búsqueda y pagina resultados.
    symbol: async function search
    lines: '65'
  limitations:
  - No búsqueda semántica de funcionalidades.
  confidence: HIGH
- id: B-08
  name: Evidencia y ubicación
  observed_status: IMPLEMENTED
  behavior: Cada arista conserva rangos UTF-8, detector, versión de regla, base y motivo.
  evidence:
  - path: internal/domain/graph.go
    observation: Define procedencia de la arista.
    symbol: type Evidence struct
    lines: '32'
  - path: internal/graph/index.go
    observation: Rechaza relaciones sin evidencia.
    symbol: if len(e.Evidence)
    lines: '107'
    test: TestIndexValidationAndIsolation
  limitations:
  - Una evidencia sintáctica no demuestra ejecución. Las relaciones de configuración pueden usar el archivo completo.
  confidence: HIGH
- id: B-09
  name: Impacto
  observed_status: IMPLEMENTED
  behavior: Recorrido BFS entrante, saliente o ambos, con profundidad, límite y confianza del camino elegido.
  evidence:
  - path: internal/graph/traverse.go
    observation: Evita repetir nodos y señala truncamiento.
    symbol: func (i *Index) Impact
    lines: '31'
    test: TestCyclesAndImpact
  limitations:
  - Un camino por visita; no calcula todos los caminos, dependencias de datos ni impacto de flujos.
  confidence: HIGH
- id: B-10
  name: Ciclos
  observed_status: IMPLEMENTED
  behavior: Calcula componentes fuertemente conexas con recorridos iterativos y admite autoaristas.
  evidence:
  - path: internal/graph/cycles.go
    observation: Aplica dos pasadas y filtro de relaciones.
    symbol: func (i *Index) Cycles
    lines: '12'
    test: TestCyclesAndImpact
  limitations:
  - Una componente puede contener varios ciclos; no enumera todos los ciclos simples.
  confidence: HIGH
- id: B-11
  name: Capturas y comparación
  observed_status: IMPLEMENTED
  behavior: Capturas inmutables JSON/GZIP validadas y comparación por ID de nodos, aristas y evidencia.
  evidence:
  - path: internal/storage/store.go
    observation: Publicación local y validación al cargar.
    symbol: func (s *Store) Save
    lines: '93'
    test: TestInterruptedCorruptAndConcurrent
  - path: internal/diff/compare.go
    observation: Rechaza raíces distintas por defecto y avisa cambios de cobertura.
    symbol: func Compare
    lines: '41'
    test: TestCompareCompatibilityAndEvidenceOrder
  limitations:
  - Solo versión snapshot-v1 admitida; no migrador ni detección de renombrados. No se probaron archivos históricos
    externos.
  confidence: HIGH
- id: B-12
  name: Exportación
  observed_status: IMPLEMENTED
  behavior: Emite JSON, GraphML, DOT y Mermaid deterministas para el grafo completo.
  evidence:
  - path: internal/exporter/export.go
    observation: Valida y serializa; usa extremos auxiliares para referencias no resueltas.
    symbol: func Write
    lines: '28'
    test: TestFormats
  limitations:
  - Formatos de dibujo simplifican datos; no se ejecutaron Graphviz ni Mermaid para validar renderizado.
  confidence: HIGH
- id: B-13
  name: Offline
  observed_status: PARTIAL
  behavior: Servidor y recursos web embebidos usan API local; análisis sin servicios remotos necesarios en el código
    revisado.
  evidence:
  - path: internal/webassets/assets.go
    observation: Incorpora los recursos web.
    symbol: go:embed
    lines: '6'
  - path: internal/webassets/files/app.js
    observation: Solo solicita API del mismo origen.
    symbol: fetch("/api/v1/
    lines: '12'
  - path: internal/api/server.go
    observation: Restringe conexiones a mismo origen.
    symbol: Content-Security-Policy
    lines: '60'
    test: TestSecurityBoundary
  limitations:
  - No se aisló la red a nivel del sistema durante una prueba de extremo a extremo. Construir requiere módulos y
    compilador disponibles.
  confidence: MEDIUM
- id: B-14
  name: C# fuera del alcance
  observed_status: IMPLEMENTED
  behavior: El scanner clasifica solo extensiones TS/JS y configuraciones admitidas.
  evidence:
  - path: internal/scanner/scan.go
    observation: No registra .cs.
    symbol: func classify
    lines: '160'
  - path: docs/backlog-mvp.md
    observation: Excluye C# explícitamente.
    symbol: alcance aprobado
  limitations:
  - No hay parser C# registrado.
  confidence: HIGH
- id: B-15
  name: Monolito modular Go
  observed_status: IMPLEMENTED
  behavior: CLI y API coordinan paquetes internos; dominio y grafo no importan Tree-sitter ni UI.
  evidence:
  - path: go.mod
    observation: Módulo Go con dependencias fijadas.
    symbol: module codeatlas
    lines: '1'
  - path: internal/application/capture.go
    observation: Orquesta scanner, análisis, snapshot y almacén.
    symbol: func CaptureWithProgress
    lines: '19'
  - path: internal/domain/graph.go
    observation: Modelo sin dependencias de infraestructura.
    symbol: type Graph struct
    lines: '58'
  limitations:
  - El analizador combina extracción y resolución en un mismo paquete.
  confidence: HIGH
- id: B-16
  name: Tree-sitter y CGO
  observed_status: IMPLEMENTED
  behavior: Binding Go y gramáticas TS/TSX y JS/JSX fijados; recursos nativos liberados tras visita.
  evidence:
  - path: go.mod
    observation: Binding v0.25.0, TS v0.23.2, JS v0.23.1 y go-pointer indirecto v0.0.1.
    symbol: github.com/tree-sitter/go-tree-sitter
    lines: '6'
  - path: internal/syntax/tree.go
    observation: Encapsula árbol nativo y cierre.
    symbol: func WithTree
    lines: '57'
    test: TestGrammars
  limitations:
  - CGO requiere compilador C para construir. La matriz CI está configurada; no se verificaron ejecuciones nativas
    de otros sistemas.
  confidence: HIGH
- id: B-17
  name: Seguridad local
  observed_status: IMPLEMENTED
  behavior: Lectura confinada, exclusiones y verificación de hashes; servidor loopback con validación Host, Origin
    y token para escrituras.
  evidence:
  - path: internal/scanner/scan.go
    observation: Relee y comprueba inventario.
    symbol: func ReadVerified
    lines: '287'
    test: TestSymlinksAndDestinations
  - path: internal/api/server.go
    observation: Aplica controles HTTP.
    symbol: func (s *Server) ServeHTTP
    lines: '55'
    test: TestSecurityBoundary
  - path: internal/storage/store.go
    observation: Confina escritura fuera del proyecto.
    symbol: func openWritableStore
    lines: '169'
    test: TestRejectProjectStoreAndCancellation
  limitations:
  - Procesos locales con acceso al puerto no se autentican como usuarios distintos.
  confidence: HIGH
differences:
- id: D-01
  topic: Módulos y componentes
  current_state: Module se crea por archivo; Project por directorio de configuración.
  proposed_state: Agrupaciones lógicas solapadas con procedencia y confirmación humana.
  gap: No hay entidad Component ni pertenencia lógica independiente. CONTAINS no expresa la semántica de revisión
    humana.
  decision: ADD
  evidence:
  - path: internal/analyzer/extract.go
    observation: Identidad de módulo por archivo.
    symbol: m.id =
    lines: '74'
  - path: internal/domain/graph.go
    observation: Nodo sin procedencia de agrupación.
    symbol: type Node struct
    lines: '22'
  - path: internal/analyzer/projects.go
    observation: Pertenencia por directorio más cercano, probable.
    symbol: func (r *resolver) buildProjects
    lines: '24'
- id: D-02
  topic: Proyección arquitectónica
  current_state: La interfaz busca Project y expande vecindades con límites.
  proposed_state: Vista inicial agregada y navegación reversible hasta evidencia.
  gap: No hay agregación lógica de aristas ni overview calculado.
  decision: EXTEND
  evidence:
  - path: internal/webassets/files/app.js
    observation: Inicializa búsqueda Project.
    symbol: async function changeSnapshot
    lines: '53'
  - path: internal/webassets/files/app.js
    observation: Acumula nodos individuales.
    symbol: function mergeNeighbors
    lines: '103'
- id: D-03
  topic: Flujos
  current_state: CALLS y BFS representan relaciones y visitas.
  proposed_state: Entradas múltiples, ramas, efectos, huecos y evidencia por tramo.
  gap: Faltan control de flujo, condiciones, entradas tipadas y efectos. Un camino del grafo no prueba secuencia.
  decision: ADD
  evidence:
  - path: internal/analyzer/imports.go
    observation: Registra referencias de llamadas.
    symbol: func (e *extractor) call
    lines: '214'
  - path: internal/graph/traverse.go
    observation: Visita cada nodo una vez.
    symbol: func (i *Index) Impact
    lines: '31'
- id: D-04
  topic: Investigación selectiva
  current_state: Búsqueda textual, vecinos y recorridos por dirección.
  proposed_state: Consultas por intención con relevancia explicable y contexto acotado.
  gap: No hay ranking por responsabilidad ni slicing de datos/control.
  decision: EXTEND
  evidence:
  - path: internal/graph/index.go
    observation: Búsqueda de nodos.
    symbol: func (i *Index) SearchKind
    lines: '186'
  - path: internal/graph/neighbors.go
    observation: Vecindad paginada.
    symbol: func (i *Index) Neighbors
    lines: '19'
- id: D-05
  topic: Impacto arquitectónico
  current_state: Impacto BFS con evidencia indirecta mediante viaEdge.
  proposed_state: Proyectar impacto a componentes y flujos candidatos.
  gap: No hay vínculos de pertenencia ni flujos para elevar el resultado.
  decision: EXTEND
  evidence:
  - path: internal/graph/traverse.go
    observation: Solo nodo, profundidad, arista y confianza.
    symbol: type Visit struct
    lines: '17'
- id: D-06
  topic: Evidencia agregada
  current_state: Las aristas tienen evidencia de sintaxis o inferencia.
  proposed_state: Conservar evidencia y certeza al agregar grupos y flujos, incluida revisión humana.
  gap: No hay representación de reglas de agrupación, aceptación humana o contribuciones múltiples.
  decision: EXTEND
  evidence:
  - path: internal/domain/graph.go
    observation: Procedencia de aristas originales.
    symbol: type Evidence struct
    lines: '32'
- id: D-07
  topic: Persistencia y compatibilidad
  current_state: snapshot-v1 guarda inventario, opciones, grafo y versiones. diff compara nodos y aristas.
  proposed_state: Persistir o recalcular agrupaciones y flujos compatibles.
  gap: No existen esos campos ni migraciones; una proyección calculada puede reutilizar capturas si usa solo datos
    presentes.
  decision: EXTEND
  evidence:
  - path: internal/snapshot/snapshot.go
    observation: Formato actual sin anotaciones ni UI.
    symbol: type Snapshot struct
    lines: '24'
  - path: internal/diff/compare.go
    observation: Comparación por identidad.
    symbol: func Compare
    lines: '41'
- id: D-08
  topic: Entrada y funcionalidad
  current_state: No existe catálogo de operaciones del dominio; hay referencias y nombres.
  proposed_state: Candidatos de entrada con etiquetas revisables y evidencia.
  gap: Sin detectores de rutas, eventos o semántica de negocio; un nombre no confirma una feature.
  decision: ADD
  evidence:
  - path: internal/analyzer/extract.go
    observation: Reconoce construcciones sintácticas generales.
    symbol: func (e *extractor) walk
    lines: '208'
  - path: internal/analyzer/imports.go
    observation: Identifica llamadas, no contratos de framework.
    symbol: func (e *extractor) call
    lines: '214'
- id: D-09
  topic: API y exportación
  current_state: API v1, CLI y cuatro formatos para grafo completo.
  proposed_state: Consumidores independientes con nuevas proyecciones compatibles.
  gap: Se requieren operaciones y representación versionadas para vistas nuevas.
  decision: EXTEND
  evidence:
  - path: internal/api/server.go
    observation: Rutas actuales.
    symbol: func (s *Server) routes
    lines: '93'
  - path: internal/exporter/export.go
    observation: Exporta grafo completo.
    symbol: func Write
    lines: '28'
- id: D-10
  topic: Rendimiento
  current_state: Índices y límites de UI; análisis vuelve a leer archivos.
  proposed_state: Medir indexación, vistas, consultas y memoria en tamaños representativos.
  gap: No hay caché incremental de extracción ni benchmarks de Go encontrados; metas del MVP sin validar aquí.
  decision: REFINE
  evidence:
  - path: internal/analyzer/resolve.go
    observation: Relee y analiza inventario.
    symbol: func Analyze
    lines: '29'
  - path: docs/propuesta-arquitectura-mvp.md
    observation: Define metas pendientes de medición.
    symbol: '### Rendimiento'
    lines: '291'
decisions:
- area: Scanner y lectura segura
  decision: KEEP
  reason: Confinamiento y límites cubren extracción.
- area: Parsing y símbolos
  decision: REFINE
  reason: Mejorar resolución con fixtures de casos indirectos.
- area: Grafo
  decision: EXTEND
  reason: Proyectar agrupaciones conservando aristas originales.
- area: Evidencias y certeza
  decision: EXTEND
  reason: Registrar contribuciones y procedencia agregadas.
- area: Arquitectura
  decision: ADD
  reason: Grupos lógicos y pertenencia múltiple explícita.
- area: Flujos
  decision: ADD
  reason: Modelar candidatos y huecos antes de inferir ramas.
- area: Investigación
  decision: EXTEND
  reason: Consultas explicables sobre datos existentes primero.
- area: Impacto
  decision: EXTEND
  reason: Elevar resultados a grupos y flujos conocidos.
- area: UI
  decision: REFINE
  reason: Reutilizar SVG e inspector para overview y foco.
- area: Snapshots y diff
  decision: EXTEND
  reason: Evaluar proyección derivada y compatibilidad.
- area: Exportadores y API
  decision: EXTEND
  reason: Mantener contratos v1 y añadir vistas versionadas.
- area: Análisis dinámico
  decision: DEFER
  reason: Requiere ejecución explícita y aislamiento; fuera de alcance.
- area: IA y LLM
  decision: DEFER
  reason: No son necesarios para primera validación determinista.
- area: Lenguajes nuevos
  decision: DEFER
  reason: Validar propuesta en TS/JS antes de ampliar.
requirements:
- id: RQ-01
  assessment: 'CONFLICTING: hay avisos de terceros, pero no se encontró LICENSE del proyecto. No se puede afirmar
    una licencia open source propia.'
  decision: ADD
  evidence:
  - third_party/licenses
  - git ls-files *LICENSE*
- id: RQ-02
  assessment: 'PARTIAL: API y assets locales; pruebas offline de red aislada pendientes.'
  decision: KEEP
  evidence:
  - internal/api/server.go
  - internal/webassets/files/app.js
- id: RQ-03
  assessment: Dependencias directas limitadas al parser y gramáticas; una indirecta.
  decision: KEEP
  evidence:
  - go.mod
  - go.sum
- id: RQ-04
  assessment: CI declara Linux, Windows y macOS; solo se ejecutó Linux en esta ronda.
  decision: REFINE
  evidence:
  - .github/workflows/ci.yml
- id: RQ-05
  assessment: Límites y recorridos acotados; no se encontraron benchmarks Go ni resultados de memoria a gran escala.
  decision: REFINE
  evidence:
  - internal/scanner/types.go
  - internal/graph/traverse.go
- id: RQ-06
  assessment: Contratos v1 de API, CLI, snapshot y exportación existentes. Sin migraciones entre versiones.
  decision: KEEP
  evidence:
  - schemas
  - internal/diff/compare.go
- id: RQ-07
  assessment: Lectura confinada y salidas externas verificadas en pruebas; no ejecuta código objetivo.
  decision: KEEP
  evidence:
  - internal/scanner/scan.go
  - internal/storage/store_test.go
- id: RQ-08
  assessment: Go y paquetes internos constituyen la base actual.
  decision: KEEP
  evidence:
  - go.mod
  - internal/domain/graph.go
- id: RQ-09
  assessment: Solo gramáticas TS/JS y variantes JSX/TSX.
  decision: KEEP
  evidence:
  - internal/syntax/parse.go
  - internal/scanner/scan.go
- id: RQ-10
  assessment: Grafo serializable y consultas independientes de UI.
  decision: KEEP
  evidence:
  - internal/domain/graph.go
  - internal/exporter/export.go
  - cmd/codeatlas/snapshot.go
research:
- reference: SciTools Understand
  url: https://documentation.scitools.com/help/dependencies/what-are-dependencies.html
  checked: true
  verification_method: DOCUMENTATION
  findings:
  - Documenta dependencias por archivo, clase y arquitectura; ofrece exploración y métricas.
  relevance: Agregar aristas entre grupos con acceso a referencias
  limitations:
  - No se instaló ni se verificó precisión o funcionamiento offline integral.
  comparison:
    problem: Comprensión y dependencias
    first_view: Navegación de entidades y gráficos
    grouping: Niveles de archivo, clase y arquitectura
    flows: Documenta trazado de lógica; orden exacto no verificado
    evidence: Referencias y configuración de dependencias
    operations: Navegación, matrices y métricas
    coverage: Varios lenguajes según documentación
    runtime: Aplicación y licenciamiento, opciones offline documentadas
    license: Comercial, licencias especiales documentadas
    adapt: Agregar aristas entre grupos con acceso a referencias
    avoid: No copiar supuestos de licencia ni depender del producto
- reference: CodeSee
  url: https://docs.codesee.io/docs/getting-started
  checked: false
  verification_method: NOT_VERIFIED
  findings:
  - La URL de documentación de la guía no fue accesible con la herramienta web.
  relevance: Evaluar navegación visual si se obtiene documentación primaria
  limitations:
  - Mapa, requisitos, estado y licencia no verificados.
  comparison:
    problem: Mapas de código según guía
    first_view: UNKNOWN
    grouping: UNKNOWN
    flows: UNKNOWN
    evidence: UNKNOWN
    operations: UNKNOWN
    coverage: UNKNOWN
    runtime: UNKNOWN
    license: UNKNOWN
    adapt: Evaluar navegación visual si se obtiene documentación primaria
    avoid: No asumir disponibilidad offline
- reference: GitNexus
  url: https://github.com/nxpatterns/gitnexus
  checked: true
  verification_method: DOCUMENTATION
  findings:
  - README describe query, context, impact y trace; licencia del repositorio PolyForm Noncommercial.
  relevance: Separar operaciones por intención sobre un índice
  limitations:
  - No se ejecutó el producto. Cobertura y calidad declaradas sin medición independiente.
  comparison:
    problem: Exploración de grafo de conocimiento
    first_view: CLI, agente y explorador web según README
    grouping: Símbolos y relaciones indexados
    flows: Trace entre símbolos; no equivale a ejecución observada
    evidence: README advierte límites por lenguaje
    operations: query, context, impact, trace, detect_changes
    coverage: Proveedores múltiples con cobertura variable
    runtime: Node.js y dependencias nativas según README
    license: PolyForm Noncommercial 1.0.0, comercial bajo licencia separada
    adapt: Separar operaciones por intención sobre un índice
    avoid: No incorporar código o dependencias sin revisar licencia
- reference: Sourcegraph
  url: https://sourcegraph.com/docs/code-navigation
  checked: true
  verification_method: DOCUMENTATION
  findings:
  - Distingue navegación basada en búsqueda de índices precisos por lenguaje.
  relevance: Distinguir resultados textuales y resolución precisa
  limitations:
  - No se desplegó ni verificó cobertura por lenguaje.
  comparison:
    problem: Navegación de símbolos
    first_view: Definición y referencias
    grouping: Identidad de símbolos mediante índices
    flows: Navegación de llamadores, no flujo completo
    evidence: Distingue precisión del índice y búsqueda
    operations: Definiciones, llamadas e implementaciones
    coverage: Según índices de lenguaje disponibles
    runtime: Servicio cloud o autohospedado según documentación
    license: Condiciones de producto no auditadas
    adapt: Distinguir resultados textuales y resolución precisa
    avoid: No equiparar coincidencia de nombres a identidad
- reference: Joern
  url: https://docs.joern.io/code-property-graph/
  checked: true
  verification_method: DOCUMENTATION
  findings:
  - CPG integra representación de código y consultas; documentación enlaza pasos de control y datos.
  relevance: Estudiar representación por capas para flujo
  limitations:
  - No se ejecutaron frontends ni análisis.
  comparison:
    problem: Análisis de patrones de código
    first_view: Consola y consultas CPG
    grouping: Capas de representación programática
    flows: Consultas de control y datos
    evidence: Nodos y relaciones del modelo
    operations: Recorridos y slicing documentados
    coverage: Frontends diversos, cobertura variable
    runtime: Requiere entorno de Joern para ejecutar
    license: Licencia no auditada en esta revisión
    adapt: Estudiar representación por capas para flujo
    avoid: No adoptar CPG completo sin medir coste
- reference: CodEx
  url: https://rakanalanazi.github.io/CodEx/
  checked: true
  verification_method: DOCUMENTATION
  findings:
  - Sitio de autores describe agrupación jerárquica de caminos de un grafo estático y navegación multinivel.
  relevance: Probar agrupación reversible con fixtures
  limitations:
  - Artículo completo no verificado; no se midieron algoritmo, estabilidad ni escalabilidad.
  comparison:
    problem: Comprensión de programas
    first_view: Vista visual multinivel
    grouping: Agrupa caminos de llamadas jerárquicamente
    flows: Caminos estáticos agrupados
    evidence: Vínculo entre niveles descrito de forma general
    operations: Búsqueda, filtros y expansión
    coverage: Cobertura de lenguajes no verificada
    runtime: Demo web descrita; requisitos locales no verificados
    license: UNKNOWN
    adapt: Probar agrupación reversible con fixtures
    avoid: No interpretar clúster como funcionalidad confirmada
- reference: C4
  url: https://c4model.com/introduction
  checked: true
  verification_method: DOCUMENTATION
  findings:
  - Define niveles de contexto, contenedor, componente y código.
  relevance: Usar vocabulario comprensible y niveles
  limitations:
  - Es una notación de documentación; no verifica extracción automática.
  comparison:
    problem: Comunicar arquitectura
    first_view: Contexto del sistema
    grouping: Abstracciones de distintos niveles
    flows: Diagramas dinámicos como vista adicional
    evidence: La notación no prescribe evidencia del código
    operations: Navegación conceptual por niveles
    coverage: Independiente del lenguaje
    runtime: Sin runtime obligatorio
    license: Sitio y diagramas CC BY 4.0
    adapt: Usar vocabulario comprensible y niveles
    avoid: No imponer equivalencia con carpetas
- reference: Sourcetrail
  url: https://github.com/CoatiSoftware/Sourcetrail
  checked: true
  verification_method: DOCUMENTATION
  findings:
  - Repositorio archivado en 2021; referencia histórica de exploración de símbolos.
  relevance: Estudiar interacción contextual
  limitations:
  - No se ejecutó ni se verificó mantenimiento de forks.
  comparison:
    problem: Exploración de fuentes
    first_view: Grafo y código
    grouping: Símbolos
    flows: Navegación de relaciones
    evidence: Ubicaciones de código según presentación
    operations: Exploración y búsqueda
    coverage: No evaluado
    runtime: Aplicación de escritorio histórica
    license: Repositorio declara software libre; términos no auditados
    adapt: Estudiar interacción contextual
    avoid: Evitar dependencia de proyecto archivado
- reference: Jerarquía de llamadas de Visual Studio
  url: https://learn.microsoft.com/en-us/visualstudio/ide/reference/call-hierarchy
  checked: true
  verification_method: DOCUMENTATION
  findings:
  - Documenta expansión de llamadas y líneas de código asociadas.
  relevance: Acceso contextual a evidencia
  limitations:
  - Referencia de interacción; no evaluada como sistema de arquitectura.
  comparison:
    problem: Navegar llamadas
    first_view: Miembro seleccionado
    grouping: Árbol de llamadas
    flows: Expansión entrante y saliente según lenguaje
    evidence: Líneas de llamadas
    operations: Jerarquía y referencias
    coverage: Varía por lenguaje
    runtime: IDE Visual Studio
    license: Producto sujeto a sus términos
    adapt: Acceso contextual a evidencia
    avoid: No basar el overview solo en expansión manual
- reference: Weiser, Program Slicing
  url: https://faculty.cc.gatech.edu/~harrold/6340/cs6340_fall2009/Readings/Weiser.Slicing.TSE.pdf
  checked: true
  verification_method: PRIMARY_PUBLICATION
  findings:
  - Define reducción respecto de un criterio de comportamiento y dependencias.
  relevance: Fundamentar las futuras proyecciones y su validación.
  limitations:
  - No se implementó ni evaluó un slicer formal.
- reference: Rohatgi et al., Feature Location
  url: https://users.encs.concordia.ca/home/a/abdelw/papers/ICPC08_RohatgiHamouRilling-MappingCode.pdf
  checked: true
  verification_method: PRIMARY_PUBLICATION
  findings:
  - Combina información estática y dinámica para localizar funcionalidades.
  relevance: Fundamentar las futuras proyecciones y su validación.
  limitations:
  - La propuesta offline estática no obtiene las trazas del estudio.
- reference: Software Architecture Reconstruction
  url: https://ietresearch.onlinelibrary.wiley.com/doi/full/10.1049/iet-sen.2019.0246
  checked: true
  verification_method: PRIMARY_PUBLICATION
  findings:
  - Propone un proceso de reconstrucción con extracción y síntesis de elementos.
  relevance: Fundamentar las futuras proyecciones y su validación.
  limitations:
  - No aporta una garantía automática sobre fronteras reales del proyecto.
scenarios:
- id: S-01
  current: Búsqueda Project y expansión manual por archivo/símbolo.
  gap: No hay overview de grupos lógicos ni corrección humana.
  validation: Medir tiempo y expansiones hasta explicar tres límites; contrastar grupos con revisión humana.
- id: S-02
  current: Se pueden seguir CALLS desde un símbolo elegido.
  gap: No hay identificación de operación de negocio, entradas múltiples ni ramas.
  validation: Fixture registrar venta con rutas y caminos alternativos anotados; evaluar candidatos y huecos.
- id: S-03
  current: Impacto entrante/saliente con límite y evidencia de paso.
  gap: No hay relaciones de definición/uso de valores ni control de flujo.
  validation: Comparar conjunto focalizado con una respuesta anotada; etiquetar alcance estructural.
- id: S-04
  current: Impacto por dependencias confirmadas o probables opcionales.
  gap: No eleva resultados a componentes o flujos.
  validation: Comparar impacto por símbolo con agregación justificada, registrando omisiones.
- id: S-05
  current: Diff de nodos/aristas y evidencia con advertencias.
  gap: No compara grupos o flujos y no detecta renombrados.
  validation: Dos capturas con cambios controlados y revisión de estabilidad de identidades.
verification:
  environment: Linux amd64; Go go1.27.5-X:nodwarf5; Node v26.13.0
  checks:
  - command: GOPROXY=off GOTOOLCHAIN=local go test -count=1 ./...
    result: PASS
    approx_seconds: 3
    scope: Suite Go completa en este entorno; tiempo conjunto aproximado con prueba Node.
  - command: node --test internal/webassets/diagram_test.cjs
    result: PASS
    approx_seconds: 0.1
    scope: Prueba de geometría del diagrama; no prueba visual en navegador.
  - command: git submodule status
    result: Sin entradas
    scope: Inspección de submódulos registrados.
  coverage: Pruebas de aliases, ambigüedad, shadowing, CommonJS, ciclos, rutas, symlinks, límites, capturas dañadas
    y seguridad HTTP presentes. No se midieron precisión/recall ni grandes grafos reales.
  not_verified:
  - Ejecución nativa Windows/macOS y resultados del servicio CI
  - Benchmark de 5000 archivos, memoria pico y latencias
  - Aislamiento completo de red a nivel del sistema
  - Compatibilidad con snapshots históricos externos y renderizadores externos
  - Cobertura de callbacks, DI, promesas y eventos de frameworks en proyectos reales
risks:
- Confundir cercanía estructural con responsabilidad de negocio o intención del autor.
- Rutas posibles pueden multiplicarse exponencialmente. Acotar profundidad, nodos y número de alternativas y señalar
  truncamiento.
- Inferencias de despacho, callbacks y datos pueden faltar. No convertir desconocimiento en ausencia.
- Un modelo de grupos mutable puede romper identidad de snapshots y comparaciones.
- El listado valida capturas completas y la comparación recalcula en memoria; evaluar coste con historiales grandes.
- CGO exige toolchains nativas para construir y validar en cada plataforma.
- La licencia propia y los avisos de distribución requieren decisión antes de publicar.
open_questions:
- ¿Las agrupaciones confirmadas deben compartirse entre usuarios o permanecer locales?
- ¿Qué conjunto de proyectos y tareas representa el éxito del producto y quién valida grupos y flujos?
- ¿Se deben versionar anotaciones humanas junto al snapshot o en un documento lateral portable?
- ¿Qué licencia se quiere para CodeAtlas?
recommendation:
  next_phase: DESIGN
  rationale: Diseñar una proyección arquitectónica reversible sobre el grafo existente y validar primero OVERVIEW
    e IMPACT con casos anotados. Después evaluar flujos candidatos y consultas focalizadas.
  prerequisites:
  - Acordar criterios de éxito y ejemplos S-01 a S-05.
  - Definir identidad, pertenencia múltiple, procedencia y revisión humana.
  - Decidir persistencia y compatibilidad con snapshot-v1 sin alterar contratos existentes.
  - Medir precisión, navegación, latencia y memoria antes de elegir clustering o slicing.
  - Aprobar una guía de implementación separada antes de modificar código.
files_changed:
- CODEX_BRIDGE.md
code_changed: false
integrity_check:
  destructive_actions: false
  source_code_changed: false
  configuration_changed: false
  dependencies_changed: false
  original_worktree_state_preserved: true
  notes: No se cambió de rama ni se instalaron dependencias. Solo se crea este archivo. No se ejecutó código del
    proyecto objetivo. Las pruebas ejecutaron únicamente CodeAtlas y fixtures controlados.
```

## CA-DESIGN-001

### CHATGPT_TO_CODEX — CA-DESIGN-001

```yaml
protocol: CODEATLAS_BRIDGE/1.0
request_id: CA-DESIGN-001
phase: DESIGN
based_on: CA-RESEARCH-001
goal: >-
  Diseñar la evolución arquitectónica de CodeAtlas desde el explorador actual
  de símbolos y dependencias hacia un sistema de comprensión progresiva del
  proyecto. La prioridad de diseño es una abstracción arquitectónica reversible
  y una vista OVERVIEW útil. Después se deben diseñar la investigación selectiva,
  el impacto a nivel de grupos y, como etapa posterior, los candidatos de flujo.

product_direction:
  central_promise: >-
    Ayudar a comprender un proyecto sin obligar al desarrollador a reconstruir
    mentalmente sus relaciones una por una.
  conceptual_areas:
    - "ARCHITECTURE: cómo está organizado el proyecto."
    - "FLOWS: qué partes podrían participar en una operación o comportamiento."
    - "INVESTIGATION: cómo obtener contexto relevante alrededor de una pregunta, elemento o comportamiento."
    - "IMPACT: qué componentes y comportamientos podrían verse afectados por un cambio."
  navigation_principle: >-
    Progressive disclosure: comenzar con abstracciones comprensibles y permitir
    descender hasta símbolos, relaciones y evidencia original. Toda abstracción
    debe permitir volver a sus contribuciones de origen.

repository_baseline:
  source: CODEX_BRIDGE.md / CA-RESEARCH-001
  repository: /home/andro/Desarrollo/Proyectos/Multiplatform/code-atlas
  branch_at_last_audit: stage
  commit_at_last_audit: 6a1d71cd9ea3c78d7d93f7c0c2b36bda86299f76
  note: >-
    Antes de realizar cualquier inspección, comprueba la ruta, rama, commit y
    estado actual del worktree. No asumas que siguen iguales al último diagnóstico.

constraints:
  - "Mantener Go como lenguaje base, salvo justificación técnica concreta."
  - "Mantener el enfoque offline-first y sin servicios remotos obligatorios."
  - "El análisis del proyecto objetivo continúa siendo estático y de solo lectura."
  - "Mantener TS/JS como alcance inmediato; no ampliar lenguajes en esta fase."
  - "Minimizar dependencias externas y preservar eficiencia y multiplataforma."
  - "Preservar CLI, API v1, snapshots existentes, diff y exportadores."
  - "No presentar caminos estáticos como trazas de ejecución observadas."
  - "No introducir IA/LLM como requisito del núcleo."
  - "No implementar análisis dinámico en esta fase."

inspect:
  - "Código y documentación actual relacionados con domain, analyzer, graph, snapshot, storage, diff, API, CLI y webassets."
  - "La matriz B-01 a B-17 y diferencias D-01 a D-10 de CA-RESEARCH-001."
  - "Los requisitos RQ-01 a RQ-10 y riesgos ya identificados."
  - "Los fixtures y pruebas existentes que puedan ampliarse para validar el diseño."
  - "Contratos JSON y compatibilidad de snapshot-v1 y API v1."

workstreams:
  W1_LOGICAL_ARCHITECTURE_GROUPS:
    objective: Diseñar cómo representar módulos/componentes/grupos lógicos sin confundirlos con archivos.
    questions:
      - "Cómo distinguir Module actual (archivo de código) de una agrupación arquitectónica."
      - "Si conviene una entidad Group/Component separada, una proyección o una extensión del grafo."
      - "Cómo representar pertenencia múltiple: un símbolo podría contribuir a más de un grupo."
      - "Cómo distinguir agrupaciones estructurales, inferidas por reglas y creadas/revisadas por una persona."
      - "Qué estados de revisión humana se necesitan: propuesta, aceptada, rechazada, editada u otros."
      - "Cómo conservar procedencia, evidencia, certeza y versión de las reglas de agrupación."
      - "Cómo generar identidades estables entre snapshots aunque cambien miembros o rutas."
    required_comparison:
      - "Alternativa A: grupos como nodos del grafo y relaciones de pertenencia."
      - "Alternativa B: grupos como proyección/overlay separado del grafo base."
      - "Alternativa C: otra alternativa justificada."
    caution: >-
      No redefinir silenciosamente Module. No asumir que una carpeta equivale a
      un módulo arquitectónico. No presentar agrupación estructural como
      responsabilidad funcional confirmada.

  W2_ARCHITECTURE_OVERVIEW:
    objective: Diseñar la vista inicial agregada y la navegación reversible.
    questions:
      - "Qué debe ver el usuario al abrir un snapshot por primera vez."
      - "Qué métricas/resúmenes ayudan a orientarse sin llenar la pantalla de ruido."
      - "Cómo agregar relaciones entre grupos y evitar mostrar todas las aristas internas."
      - "Cómo abrir un grupo, ver sus componentes y descender hasta símbolos/evidencias."
      - "Cómo representar dependencias externas, ciclos, grupos aislados y elementos sin clasificar."
      - "Cómo evitar que la vista se convierta en un grafo gigante ilegible."
      - "Cómo reutilizar el SVG/inspector actual o qué cambios de UX serían necesarios."
    required_output:
      - "Un recorrido de usuario desde abrir proyecto hasta inspeccionar una relación."
      - "Bocetos textuales o diagramas Mermaid sencillos de vistas y navegación."
      - "Datos mínimos que necesita la UI y operaciones API/servicios que los entregan."

  W3_SELECTIVE_INVESTIGATION:
    objective: Diseñar consultas por intención que reutilicen el grafo y las abstracciones.
    candidate_intents:
      - "UNDERSTAND: obtener el contexto de un grupo, símbolo u operación candidata."
      - "LOCATE: encontrar implementaciones relacionadas con una responsabilidad o término."
      - "INVESTIGATE: obtener relaciones relevantes y caminos explicables desde un punto focal."
      - "IMPACT: identificar grupos y candidatos de flujo conectados con un símbolo o grupo modificado."
    questions:
      - "Qué puede resolverse con consultas sobre el grafo existente antes de añadir análisis nuevo."
      - "Cómo priorizar resultados sin ocultar relaciones importantes."
      - "Cómo explicar por qué cada elemento aparece en el resultado."
      - "Qué diferencia existe entre una consulta de vecindad, un slice aproximado y un slicing formal."
      - "Qué límites de profundidad, nodos, alternativas y truncamiento se requieren."
    caution: >-
      No llamar Program Slicing a un BFS o a un filtro de vecinos. Separar
      proyecciones por dependencias estructurales de slicing formal de datos/control.

  W4_FLOW_CANDIDATES:
    objective: Diseñar el modelo futuro de operaciones y recorridos reconstruidos estáticamente, sin prometer ejecución real.
    questions:
      - "Qué significa exactamente EntryPoint, OperationCandidate y FlowCandidate."
      - "Qué señales estáticas permiten proponer puntos de entrada en TS/JS."
      - "Cómo tratar controladores, rutas, listeners, callbacks, eventos, exports, comandos CLI, tareas y funciones públicas."
      - "Cómo representar varias entradas, ramas, alternativas, ciclos, callbacks, llamadas indirectas, huecos sin resolver y caminos truncados."
      - "Cómo mantener evidencia por tramo y distinguir confirmado/probable/no resuelto."
      - "Qué detectores específicos de frameworks conviene aplazar y cómo hacerlos extensibles."
      - "Cómo evitar la explosión combinatoria de caminos."
    required_model_distinctions:
      - "STATIC_RELATION: relación deducida del código fuente."
      - "STATIC_FLOW_CANDIDATE: recorrido posible construido mediante reglas estáticas."
      - "OBSERVED_TRACE: recorrido capturado durante una ejecución instrumentada."
    caution: >-
      OBSERVED_TRACE queda fuera de alcance. Un nombre como createOrder no
      demuestra por sí solo que exista una funcionalidad de negocio llamada
      "crear pedido". Los candidatos semánticos deben ser revisables.

  W5_IMPACT_AND_SNAPSHOTS:
    objective: Diseñar el impacto agregado y la evolución compatible de persistencia.
    questions:
      - "Cómo proyectar el impacto de símbolos a grupos y candidatos de flujo."
      - "Cómo propagar y mostrar certeza sin inflar la confianza de un camino."
      - "Qué se calcula bajo demanda y qué se persiste."
      - "Comparar persistencia dentro de snapshot-v2, sidecar/anotaciones externas y proyección derivada/recalculada."
      - "Cómo mantener lectura de snapshot-v1 y diff actual sin romper contratos."
      - "Cómo comparar agrupaciones y anotaciones entre snapshots sin asumir que una identidad cambiante es un renombrado real."
    required_comparison:
      - "Reutilizar snapshot-v1 y calcular proyecciones bajo demanda."
      - "Añadir un formato versionado nuevo, manteniendo lectura v1."
      - "Persistir revisiones humanas fuera del snapshot base."
      - "Otra alternativa justificada."

  W6_VALIDATION_AND_PERFORMANCE:
    objective: Proponer cómo demostrar que la nueva experiencia mejora la comprensión.
    questions:
      - "Qué proyectos/fixtures representativos TS/JS se necesitan."
      - "Cómo construir ground truth revisado por personas para grupos, entradas y flujos."
      - "Qué medir: precision/recall, cobertura, falsos positivos, tiempo para responder tareas, pasos de navegación, latencia, memoria y tamaño de snapshots."
      - "Cómo cubrir proyectos pequeños, medianos, grandes y patrones dinámicos."
      - "Qué objetivos iniciales son razonables y cuáles deben medirse antes de fijarlos."
      - "Cómo probar offline real y builds nativos Linux/Windows/macOS."

  W7_REQUIREMENTS_AND_RELEASE:
    objective: Contrastar el diseño con los requisitos no funcionales y riesgos de publicación.
    questions:
      - "Qué implica CGO/Tree-sitter para la distribución multiplataforma."
      - "Cómo validar offline-first sin depender solo de inspección del código."
      - "Cómo documentar dependencias, avisos de terceros y licencia propia."
      - "La auditoría no encontró una licencia propia de CodeAtlas; proponer opciones y consecuencias, sin elegir en nombre del propietario."
      - "Identificar riesgos de seguridad, rendimiento, compatibilidad y mantenimiento."

required_decisions:
  - "Decidir si el overview arquitectónico se puede construir inicialmente solo con datos actuales."
  - "Definir el límite entre grafo base y proyecciones derivadas."
  - "Recomendar un modelo de grupos con pertenencia múltiple y procedencia."
  - "Recomendar la estrategia de persistencia compatible con snapshot-v1."
  - "Separar MVP arquitectónico, evolución de investigación y evolución de flujos."
  - "Identificar qué decisiones requieren aprobación del propietario antes de implementar."

expected_output:
  append_to: CODEX_BRIDGE.md
  section: CODEX_TO_CHATGPT — CA-DESIGN-001
  include:
    - "Estado actual de repositorio: ruta, rama, commit y worktree antes/después."
    - "Resumen ejecutivo de la propuesta de diseño."
    - "Alternativas consideradas por cada decisión relevante, con ventajas, costes y riesgos."
    - "Modelo conceptual y entidades/relaciones propuestos."
    - "Diagramas Mermaid de arquitectura, navegación y ciclo de análisis."
    - "Contratos conceptuales de servicios/API y datos requeridos por la UI."
    - "Plan de compatibilidad para snapshot-v1, API v1, CLI, diff y exportadores."
    - "Fases sugeridas y criterios de aceptación verificables, sin convertirlo aún en backlog de implementación detallado."
    - "Estrategia de validación funcional, precisión y rendimiento."
    - "Decisiones pendientes del propietario, enumeradas como Q-01, Q-02, etc., con opciones concretas."
    - "Recomendación de siguiente fase y qué no se debe implementar todavía."
    - "Evidencias: rutas, símbolos, líneas aproximadas, contratos y pruebas relevantes."
    - "Qué no pudo verificarse y por qué."

  response_quality:
    - "Distinguir HECHO_VERIFICADO, INFERENCIA, PROPUESTA y PENDIENTE."
    - "No repetir como verificados los hallazgos de investigación externa que no se ejecutaron."
    - "No copiar código de herramientas homólogas; revisar licencias antes de proponer dependencias."
    - "No inventar métricas ni objetivos de rendimiento."
    - "Si un requisito no puede resolverse con el código actual, decirlo explícitamente."

  completion_fields:
    - "recommendation.next_phase"
    - "recommendation.rationale"
    - "open_questions"
    - "files_changed"
    - "code_changed"
    - "integrity_check"

do_not:
  - "No modificar código fuente ni tests."
  - "No modificar configuración, dependencias, go.mod o go.sum."
  - "No cambiar de rama ni realizar operaciones destructivas de Git."
  - "No implementar ni generar migraciones."
  - "No reemplazar ni reformatear documentación existente."
  - "No iniciar la guía de implementación todavía."
  - "No ejecutar el proyecto analizado ni sus aplicaciones."
  - "No asumir que todos los hallazgos de la ronda anterior siguen vigentes sin comprobar el estado actual."

completion_criteria:
  - "La propuesta distingue explícitamente arquitectura, flujos, investigación e impacto."
  - "La abstracción es reversible hasta los símbolos y evidencias originales."
  - "Module conserva su significado actual o se justifica cuidadosamente cualquier evolución."
  - "Los grupos pueden tener pertenencia múltiple o se explica una limitación alternativa."
  - "Los candidatos de flujo no se presentan como trazas de ejecución."
  - "Se propone una primera fase pequeña y medible que no exige un rediseño total."
  - "Se analiza compatibilidad con snapshot-v1 y API v1."
  - "Se identifican decisiones que requieren aprobación humana."
  - "No se modifica código ni configuración."
```

### CODEX_TO_CHATGPT — CA-DESIGN-001

~~~yaml
protocol: CODEATLAS_BRIDGE/1.0
request_id: CA-DESIGN-001
based_on: CA-RESEARCH-001
status: DONE
repository:
  root: /home/andro/Desarrollo/Proyectos/Multiplatform/code-atlas
  branch: stage
  commit: 6a1d71cd9ea3c78d7d93f7c0c2b36bda86299f76
  worktree_before: "?? CODEX_BRIDGE.md, respuesta de investigación preexistente"
  worktree_after: "?? CODEX_BRIDGE.md, únicamente ampliado"
  preexisting_changes_preserved: true
executive_summary:
  fact: "El grafo v1 contiene símbolos, relaciones y evidencias, con consultas de adyacencia e impacto."
  proposal: "Calcular una proyección arquitectónica versionada sobre snapshot-v1. Mantener grupos revisados en un documento lateral opcional."
  inference: "Es viable un primer OVERVIEW estructural con datos actuales. Las responsabilidades de negocio requieren validación humana."
  pending: "Medir utilidad y coste con proyectos representativos antes de adoptar clustering o análisis de flujo."
decisions:
  architecture: "Proyección separada del grafo base, con pertenencias múltiples explícitas."
  overview: "Primero grupos estructurales trazables y dependencias agregadas. Expandir a símbolos y evidencia."
  persistence: "Recalcular proyecciones automáticas. Persistir revisiones humanas en un documento lateral versionado y opcional."
  investigation: "Consultas estructurales acotadas con motivos por resultado. Slicing formal queda fuera de esta etapa."
  flows: "Diseñar candidatos estáticos posteriores. No crear trazas observadas ni inferir orden de ejecución desde CALLS."
  compatibility: "Conservar contratos v1 y sumar servicios de lectura versionados para las proyecciones."
workstreams:
  W1_LOGICAL_ARCHITECTURE_GROUPS: "Modelo y alternativas en la sección W1."
  W2_ARCHITECTURE_OVERVIEW: "Navegación, datos y servicios en W2."
  W3_SELECTIVE_INVESTIGATION: "Intenciones, ranking y límites en W3."
  W4_FLOW_CANDIDATES: "Modelo futuro y huecos en W4."
  W5_IMPACT_AND_SNAPSHOTS: "Impacto, identidad y persistencia en W5."
  W6_VALIDATION_AND_PERFORMANCE: "Plan de medición en W6."
  W7_REQUIREMENTS_AND_RELEASE: "Distribución, licencias y seguridad en W7."
recommendation:
  next_phase: DESIGN_APPROVAL
  rationale: "Resolver decisiones del propietario y aprobar un piloto de OVERVIEW sobre v1 antes de redactar una guía de implementación."
  do_not_start:
    - "Migraciones del grafo base, clustering automático semántico o reescritura de UI."
    - "Slicing formal, instrumentación, trazas dinámicas, IA o nuevos lenguajes."
open_questions:
  - id: Q-01
    decision: "Granularidad inicial"
    options: ["Agrupación estructural por proyecto/directorio con etiquetas explícitas", "Agrupación inferida por conectividad desde el inicio"]
    recommendation: "Primera opción, medir antes de inferir."
  - id: Q-02
    decision: "Revisiones humanas"
    options: ["Documento lateral local y portable", "Solo sesión temporal", "Integrarlas en un futuro snapshot-v2"]
    recommendation: "Documento lateral opcional, después de validar el overview."
  - id: Q-03
    decision: "Corpus de aceptación"
    options: ["Fixtures TS/JS y proyectos reales autorizados", "Solo fixtures controlados"]
    recommendation: "Combinar ambos con revisión humana."
  - id: Q-04
    decision: "Primera intención posterior a OVERVIEW"
    options: ["IMPACT de grupos", "INVESTIGATE focalizado", "Ambas tras el piloto"]
    recommendation: "Impacto de grupos primero por reutilizar recorridos existentes."
  - id: Q-05
    decision: "Licencia del proyecto"
    options: ["MIT o Apache-2.0 permisivas", "GPL-3.0 copyleft", "Mantener sin licencia pública hasta decidir"]
    recommendation: "Decisión del propietario tras revisar compatibilidad y obligaciones."
files_changed: [CODEX_BRIDGE.md]
code_changed: false
integrity_check:
  destructive_actions: false
  source_code_changed: false
  tests_changed: false
  configuration_changed: false
  dependencies_changed: false
  branch_changed: false
  previous_round_preserved: true
  notes: "Solo se añade esta ronda al bridge preexistente. No se ejecutaron proyectos objetivo."
~~~

#### Base del diseño y evidencia

HECHO_VERIFICADO — La ruta y el commit coinciden con la auditoría anterior. El único archivo sin seguimiento era el bridge. La inspección actual confirma que Node, Edge y Evidence tienen tipos cerrados por validación, que Module se crea por archivo y que la pertenencia a Project se infiere por directorio cercano.

- internal/domain/graph.go, Node, Edge y Evidence, líneas 22–49.
- internal/analyzer/extract.go, extract, línea 71, crea File y Module.
- internal/analyzer/projects.go, buildProjects, línea 24, crea Project y CONTAINS.
- internal/graph/index.go, New, línea 56, valida tipos y extremos. SearchKind, línea 186, busca nodos.
- internal/graph/traverse.go, Impact, línea 31, realiza BFS y conserva una arista por visita.
- internal/snapshot/snapshot.go, Snapshot y Validate, líneas 24 y 98 aproximadamente, definen y validan snapshot-v1.
- internal/diff/compare.go, Compare, línea 41, compara por ID y evidencia.
- internal/api/server.go, routes y graphQuery, ofrecen operaciones v1; ServeHTTP aplica controles locales.
- internal/webassets/files/app.js, changeSnapshot, expand y mergeNeighbors, líneas 53–115, buscan Project y expanden hasta límites visuales.
- schemas/graph-v1.schema.json y schemas/snapshot-v1.schema.json prohíben propiedades adicionales. Las extensiones deben tener contratos separados o versiones nuevas.

HECHO_VERIFICADO — Las pruebas existentes TestIndexValidationAndIsolation, TestCyclesAndImpact, TestAnalyzeModulesSymbolsAndEvidence, TestNearestProjectAndReferences, TestCompareCompatibilityAndEvidenceOrder, TestCaptureRoundTripAndImmutable y TestSecurityBoundary cubren partes de esta base. La ronda anterior ejecutó go test y las pruebas de geometría en Linux. En esta ronda de diseño se inspeccionaron código y contratos, sin repetir las pruebas.

INFERENCIA — Los datos actuales bastan para agrupar por estructura física y agregar relaciones existentes. No bastan para identificar automáticamente responsabilidades de negocio, condiciones de ramas, orden temporal ni dependencias de valores.

#### W1 · Grupos arquitectónicos

PROPUESTA — Conservar graph-v1 como registro estructural inmutable. Crear una proyección derivada y versionada que referencie IDs del grafo. Module mantiene su significado de módulo de código por archivo. ArchitectureGroup representa una agrupación lógica y puede tener categoría component o module. Una agrupación puede incluir elementos de varios archivos.

Modelo conceptual propuesto

- ArchitectureProjection: versión, snapshotId, hash del grafo base, versión de reglas, opciones, estado de cobertura y diagnósticos.
- ArchitectureGroup: groupId, nombre, categoría, origen, regla y versión, explicación y referencias de evidencia. Origen detected para una declaración explícita, inferred para heurística y manual para creación humana.
- Membership: groupId, nodeId, tipo de pertenencia, procedencia y evidencias. La pareja puede aparecer en varios grupos. Una relación padre-hijo opcional entre grupos forma un DAG validado contra ciclos.
- GroupDependency: origen y destino de grupo, tipos de arista, conjunto de edgeId originales, conteos por resolución y referencias sin destino asociadas. Las aristas internas se cuentan por separado.
- ReviewDecision: identificador manual, autor opcional, fecha, decisión proposed/accepted/rejected, revisión anterior y evidencia revisada. Editar crea una revisión nueva y exige volver a aceptar si cambió el significado.
- Una agrupación aceptada por una persona conserva el origen de sus señales. La aceptación no convierte una llamada probable en confirmada.

Comparación de alternativas

| Alternativa | Ventaja | Coste y riesgo | Decisión |
| --- | --- | --- | --- |
| A. Grupos como nodos y pertenencias en el grafo | Consultas uniformes y exportación directa | Cambia tipos cerrados, esquemas, validación, diff y semántica de v1 | Descartar para el piloto |
| B. Proyección separada | Reutiliza v1, permite múltiples pertenencias y recalcular | Requiere contrato de proyección y unión con evidencia base | Recomendada |
| C. Solo carpetas en la UI | Implementación inicial pequeña | No expresa grupos lógicos ni revisión reproducible fuera de la UI | Usar carpetas como señal inicial, no como modelo definitivo |

Algoritmo inicial propuesto

1. Indexar nodos y aristas de un snapshot validado. Crear grupos estructurales por marcador de proyecto y directorio relativo configurable, con regla explícita y etiqueta estructural.
2. Asignar pertenencias con evidencia de ruta y referencias a nodos. Mantener una categoría sin clasificar y representar dependencias externas aparte. No asignar significado de negocio por coincidencia de nombres.
3. Agregar aristas entre grupos para tipos admitidos. Para cada arista base obtener grupos de sus extremos y eliminar duplicados por edgeId dentro de cada par. Separar enlaces internos, externos y sin resolver. Con múltiples pertenencias una arista puede contribuir a varios pares. Mostrar ese solapamiento y evitar sumar los pares como si fueran hechos independientes.
4. Conservar referencias a todas las aristas contribuyentes mediante páginas. Mostrar conteos por certeza y la menor confianza del camino cuando se trate de recorridos. Un resumen mixto no recibe certeza superior a sus contribuciones.
5. Ordenar de forma determinista. Limitar grupos visibles y relaciones. El trabajo depende de V, E y del producto de pertenencias por extremo. Limitar ese producto y reportar resultados truncados.

Identidad automática basada en espacio de nombres de regla, versión de criterio y clave estructural relativa a raíz. Es estable mientras se conserve esa clave, aunque cambien miembros. Un movimiento o cambio de criterio puede cambiar el ID. Para grupos humanos usar UUID persistente local. Una sugerencia de continuidad entre snapshots usa solapamiento de miembros y evidencia, con confirmación explícita. No inferir renombrados automáticamente.

#### W2 · Vista OVERVIEW y navegación

PROPUESTA — Al abrir una captura mostrar grupos principales con etiquetas de origen, cantidad de símbolos, dependencias entrantes/salientes y cobertura parcial. Mostrar ciclos como componentes fuertemente conexas del grafo agregado, grupos aislados y número de elementos sin clasificar. Los ciclos agregados pueden surgir del agrupamiento y no demuestran recursión entre símbolos. Los filtros de certeza se muestran junto a las métricas.

Recorrido de usuario

1. Abrir captura y ver un resumen con grupos y enlaces agregados.
2. Seleccionar un grupo para ver sus miembros, límites y reglas de asignación.
3. Abrir una relación agregada para consultar sus contribuciones paginadas.
4. Seleccionar una arista original y ver su ubicación, detector y motivo en el inspector.
5. Volver al nivel anterior conservando filtros y selección.

~~~mermaid
flowchart TD
  A[Captura v1] --> B[Resumen arquitectónico]
  B --> C[Grupo seleccionado]
  C --> D[Miembros y dependencias]
  B --> E[Relación entre grupos]
  E --> F[Aristas originales]
  D --> F
  F --> G[Evidencia y ubicación]
~~~

El SVG actual puede reutilizarse con tarjetas de grupo y enlaces agregados. Añadir una lista accesible para selección, navegación por nivel y paginación. Priorizar los grupos más conectados con un criterio visible, ofrecer búsqueda de los ocultos y avisar del recorte. Evitar que el límite visual actual de 150 nodos y 350 aristas sea una promesa de escalabilidad. El inspector actual muestra datos JSON y ubicaciones, sin copia de fuentes en el snapshot. Una eventual vista de código requiere diseño de lectura segura y consentimiento separado.

Datos mínimos de UI: grupo, origen, estado de revisión, conteos por certeza, cobertura, enlaces agregados, miembros, cursores o desplazamientos, identificadores base y explicación de inclusión. Mantener contexto de captura y versión de proyección en cada solicitud.

#### W3 · Investigación selectiva

PROPUESTA — Las intenciones operan sobre el mismo grafo y la proyección, con un criterio explícito. UNDERSTAND devuelve contexto de un grupo o símbolo. LOCATE busca términos en nombres y rutas y presenta candidatos con señales observables. INVESTIGATE combina relaciones entrantes y salientes alrededor de una selección. IMPACT sigue dependencias en dirección elegida y proyecta resultados a grupos.

Aplicar primero filtros de tipos, certeza y alcance. Ordenar por coincidencia exacta, proximidad y evidencia disponible mediante una regla determinista explicable. Incluir en cada resultado el motivo, la arista o cadena de respaldo y su certeza. La paginación, el límite de profundidad, el máximo de nodos/aristas y el presupuesto de alternativas deben formar parte del contrato. Mostrar truncamiento y filtros excluidos. Medir el efecto de ranking antes de fijar valores predeterminados.

Un recorrido BFS conserva un camino por nodo y pierde alternativas. Una vista estructural focalizada puede ampliarse con caminos acotados, sin describirse como slicing formal. Un slice aproximado basado en dependencias de valores requiere datos adicionales y reglas explícitas. Slicing formal requiere criterios de programa, dependencias de control y datos y una definición de corrección que el modelo actual no contiene. No prometer resultados sobre valores a partir de CALLS o REFERENCES.

#### W4 · Candidatos de flujo posteriores

PROPUESTA — STATIC_RELATION es una arista del código. EntryPoint es un símbolo o registro identificado como posible entrada con señal y regla, por ejemplo un export o registro de ruta soportado. OperationCandidate es una etiqueta revisable que asocia entradas candidatas a una posible operación. FlowCandidate es un subgrafo dirigido de relaciones posibles con entradas, participantes, alternativas, huecos, límites y evidencia. OBSERVED_TRACE queda fuera del alcance y requeriría ejecución instrumentada en otro contexto.

Para una primera evaluación, reconocer exports y patrones de registro explícitos mediante detectores optativos por framework y versión. Un handler puede participar en varias operaciones. Un callback registrado no demuestra que se invoque. Promesas, eventos, inyección y despacho dinámico generan huecos o conexiones probables justificadas. No ordenar llamadas a partir de nombres o de orden de aparición.

Las ramas y salidas requieren extraer y persistir control de flujo por función, con condiciones y procedencia. La evaluación inicial puede mostrar subgrafos de llamadas posibles sin ramas confirmadas. Para soportar ramas habrá que incorporar datos nuevos o reanalizar con una versión de analizador que los produzca. Las capturas v1 no contienen esa información.

Controlar ciclos con visitados y componentes fuertemente conexas; limitar profundidad, nodos, aristas, tiempo y alternativas. Mostrar referencias de retorno y motivo de corte. No enumerar todos los caminos. Comparar con fixtures de varias entradas y salidas, llamadas indirectas y ausencia de resolución.

#### W5 · Impacto, persistencia y compatibilidad

PROPUESTA — Para impacto de grupos iniciar el recorrido en símbolos seleccionados o miembros del grupo, seguir aristas entrantes admitidas y proyectar cada visita. Conservar por resultado el símbolo origen, camino elegido y mínima certeza. Deduplicar por grupo sin ocultar los símbolos que lo justifican. Señalar los candidatos de flujo afectados solo cuando existan vínculos explícitos. El resultado indica impacto potencial y cobertura limitada.

Opciones de persistencia

| Opción | Ventaja | Coste y riesgo |
| --- | --- | --- |
| Proyección recalculada desde v1 | Sin migración y funciona con capturas existentes | Coste de consulta y cambios de resultado al cambiar reglas |
| snapshot-v2 | Reproduce una proyección congelada con el snapshot | Migración y mantenimiento de dos lectores, mayor tamaño y acoplamiento |
| Documento lateral de revisiones | Revisión humana portable sin alterar captura | Validar asociación, versiones, conflictos y referencias obsoletas |

Recomendar cálculo bajo demanda para la primera fase y caché descartable por hash del grafo, reglas y opciones si las mediciones lo justifican. Para revisiones humanas usar documento lateral versionado, asociado a rootId y snapshotId o hash de contenido, con ID propio, procedencia y revisión. Guardarlo fuera del proyecto analizado y permitir importación/exportación explícita. Aplicar límites de tamaño y validación de IDs y rutas. No modificar las capturas publicadas.

Al abrir otra captura, comparar referencias estables y marcar miembros faltantes o ambiguos. Ofrecer propuesta de correspondencia para revisión. Comparar grupos por ID y versión de reglas, distinguir cambios de miembros, evidencia y decisiones. Con reglas diferentes advertir de cambios de cobertura. Sin asociación explícita mostrar altas/bajas. La comparación v1 de nodos y aristas permanece intacta.

~~~mermaid
flowchart LR
  A[Scanner y análisis TS/JS] --> B[Grafo validado v1]
  B --> C[Snapshot v1 inmutable]
  C --> D[Proyector arquitectónico]
  E[Reglas versionadas] --> D
  F[Revisiones locales opcionales] --> D
  D --> G[Overview y consultas]
  C --> H[CLI API diff y exportación v1]
~~~

No cambiar el formato de snapshot-v1 ni añadir campos al JSON existente. API v1 y comandos actuales conservan semántica y códigos de salida. Las nuevas vistas usan endpoints separados y versión propia. Exportaciones actuales siguen representando el grafo base. Una futura exportación de proyecciones necesita su propio esquema y marca de procedencia.

#### Contratos conceptuales de servicios

PROPUESTA — Los nombres y rutas siguientes son candidatos de diseño y requieren aprobación de contratos antes de implementar.

| Servicio | Entrada | Salida |
| --- | --- | --- |
| ProjectArchitecture | snapshotId, ruleVersion, opciones, revisión opcional | projectionId, cobertura, diagnósticos |
| GetOverview | projectionId, filtros, límite y cursor | grupos, dependencias agregadas, conteos, nextCursor, truncated |
| GetGroup | projectionId, groupId, cursor | miembros, señales, grupos relacionados |
| GetContribution | projectionId, relación agregada, cursor | edgeIds, nodos y evidencia original |
| Investigate | snapshotId, projectionId opcional, intención, foco, filtros y presupuesto | resultados, motivos, caminos, certeza y truncamiento |
| CompareProjections | dos proyecciones compatibles | cambios de grupos, miembros, evidencia y advertencias |

Rutas propuestas bajo /api/v2/architecture para lectura de proyecciones, grupos y contribuciones. /api/v2/investigations para consultas acotadas. La elección entre GET para consultas pequeñas y POST para solicitudes estructuradas debe evaluar tamaño y caché. Los POST conservarán token y validaciones de origen actuales. Errores estructurados para captura inválida, versión no soportada y presupuesto excedido. No habilitar rutas de lectura arbitraria ni servicios externos.

#### Ciclo de análisis

~~~mermaid
sequenceDiagram
  participant U as Usuario
  participant A as Aplicación local
  participant S as Snapshot v1
  participant P as Proyector
  participant V as Vista
  U->>A: Analizar proyecto
  A->>A: Descubrir y analizar solo lectura
  A->>S: Validar y guardar
  U->>P: Abrir overview de captura
  P->>S: Leer grafo validado
  P->>P: Agrupar y agregar evidencia
  P-->>V: Grupos y dependencias
  U->>V: Inspeccionar relación
  V->>P: Solicitar contribuciones
  P-->>V: IDs y evidencia
~~~

#### W6 · Validación y rendimiento

PROPUESTA — Usar fixtures TS/JS con módulos simples, grupos que cruzan carpetas, varios puntos de entrada, ciclos, callbacks, imports ambiguos, proyectos sin manifiesto y fuentes defectuosas. Complementar con repositorios reales autorizados de tamaños pequeño, mediano y grande. Registrar versiones, plataforma, CPU, RAM, disco y condiciones de caché.

Crear respuestas de referencia revisadas por personas para límites de grupos, pertenencias, entradas y flujos candidatos. Registrar desacuerdos y mantener categorías inciertas. Medir precisión y recall de relaciones contra referencias anotadas, cobertura de casos y tasa de evidencia navegable. Separar resultados de reglas estructurales de inferencias de negocio.

Para tareas de orientación, comprensión de operación, localización e impacto, comparar la interfaz actual con la propuesta mediante tareas equivalentes y orden alternado. Medir tiempo, expansiones, aciertos y errores. Evitar usar solo cantidad de nodos como indicador de comprensión.

Medir tiempo de escaneo, análisis, proyección, latencias de consulta y render, memoria pico y tamaño de snapshots y revisiones. Ensayar límites y truncamiento con grafos densos. Establecer objetivos tras medir la línea base. La propuesta original menciona 5000 archivos y 500000 líneas como escenario objetivo, sin resultados medidos confirmados en esta ronda.

Criterios verificables del piloto

- Cada enlace agregado permite recuperar todas sus aristas contribuyentes, con certeza y evidencia.
- Repetir una proyección con iguales entradas produce iguales IDs y orden.
- Un símbolo puede pertenecer a dos grupos sin duplicar contribuciones dentro del mismo par.
- Una captura v1 se abre sin reescritura y el diff y las exportaciones v1 mantienen sus resultados.
- Los resultados limitados declaran truncamiento y permiten buscar elementos omitidos.
- Las tareas de orientación y cambio se evalúan frente a la interfaz actual con un corpus documentado. Los umbrales de mejora se acuerdan antes de la prueba comparativa.

#### W7 · Requisitos y publicación

PROPUESTA — Mantener Go, CGO y Tree-sitter durante el piloto. La compilación necesita toolchain C compatible, y los binarios deben validarse en equipos nativos de Linux, Windows y macOS. La matriz .github/workflows/ci.yml está configurada, pero esta ronda no verificó resultados del servicio ni binarios en esos sistemas.

Probar en un entorno sin red las operaciones esenciales sobre un binario construido previamente. Verificar que el proyecto objetivo no cambie mediante inventarios antes y después. Repetir pruebas de seguridad de rutas, enlaces, límites, token, host y origen para las nuevas operaciones. Una proyección no debe confiar en IDs o anotaciones suministrados por el cliente sin validación.

Conservar inventario de dependencias y avisos de third_party/licenses. La licencia propia sigue pendiente. MIT ofrece términos permisivos simples, Apache-2.0 incorpora condiciones y concesión expresa de patentes, y GPL-3.0 introduce obligaciones de copyleft para distribución. Revisar compatibilidad con las dependencias y objetivos del propietario antes de elegir. No incorporar bibliotecas nuevas en el piloto sin justificar su coste.

Riesgos principales son falsos límites arquitectónicos, multiplicación de pertenencias, coste de agregación en grafos densos, pérdida de contexto al comparar reglas, lecturas de fuentes no autorizadas y sobreinterpretación de caminos. Mitigar con procedencia visible, presupuestos, contratos versionados y revisión humana.

#### Fases y aceptación

1. Piloto arquitectónico. Proyección estructural reversible y OVERVIEW de lectura. Aceptar con determinismo, trazabilidad, compatibilidad v1 y evaluación inicial S-01.
2. Revisión y consultas. Documento lateral si se aprueba, IMPACT de grupos e INVESTIGATE. Aceptar con pruebas de pertenencia múltiple, truncamiento, cobertura y S-03/S-04.
3. Flujos candidatos. Evaluar entradas explícitas y subgrafos posibles, después datos de control de flujo si se justifican. Aceptar con fixtures de ramas, huecos y varios puntos de entrada y revisión S-02.
4. Evolución de comparación. Contrastar proyecciones y revisiones con S-05 cuando se estabilicen sus identidades. Mantener comparación y exportaciones v1.

Estas fases son una propuesta de diseño. La guía de implementación detallada requiere decisiones del propietario y aprobación independiente.

#### Pendientes y límites

PENDIENTE — No se construyó un prototipo ni se midieron precisión, latencia, memoria, usabilidad o capacidad de agrupación en esta ronda. Las hipótesis de mejora requieren experimentos. No se verificó cobertura de frameworks o continuidad automática de IDs tras movimientos. No se ejecutaron binarios nativos de otras plataformas ni se modificaron pruebas.

INFERENCIA — La evidencia disponible permite empezar por agrupaciones estructurales. La detección de responsabilidades semánticas y de ramas necesita señales o análisis adicionales. Las opciones Q-01 a Q-05 deben resolverse antes de preparar una guía de implementación aprobable.

#### Precisiones de aceptación del piloto

PROPUESTA — La regla inicial define grupos por proyecto detectado y por directorios relativos a una profundidad configurable. Una regla de pertenencia vincula símbolos al grupo de su archivo mediante la ruta de inventario y la cadena de contención disponible. Cuando falte una marca de proyecto se usa una agrupación raíz estructural identificada como tal. Los elementos sin ruta o con pertenencia ambigua quedan visibles en sin clasificar. La selección de nivel evita agregar simultáneamente padres e hijos en la misma vista.

Las dependencias agregadas usan por defecto IMPORTS, CALLS, REFERENCES, IMPLEMENTS, EXTENDS, PROJECT_REFERENCES y DEPENDS_ON. CONTAINS sirve para navegar pertenencia. EXPORTS y otros tipos se pueden habilitar explícitamente. La vista separa referencias sin destino y probables de confirmadas. Cada par de grupos conserva edgeIds únicos y el criterio que asignó cada extremo. Un mismo edgeId puede aparecer en varios pares por pertenencia múltiple.

La clave de proyección incluye identidad del grafo, versión de regla, opciones normalizadas y revisión lateral. Los cursores se vinculan a esa clave y a los filtros para evitar mezclar páginas de distintas proyecciones. La identidad del grafo puede calcularse mediante hash canónico de graph-v1, que hoy carece de un campo propio para ello. Un cambio de regla invalida caché y comparabilidad directa.

La primera prueba de utilidad compara tareas S-01 y S-04 con el explorador actual. Para cada conjunto anotado, precisión = aciertos / resultados propuestos y recall = aciertos / elementos de referencia. Registrar casos sin denominador como no aplicables. Medir por separado grupos, pertenencias, entradas y relaciones. Evaluar la trazabilidad comprobando que cada contribución abre una arista válida. Registrar desacuerdos entre revisores y separar casos inciertos.

PENDIENTE — Definir presupuestos de latencia, memoria y tamaños tras medir la línea base en equipos documentados. Registrar tiempos en frío y caliente, percentiles de consultas, memoria pico, tamaño de captura y resultados de truncamiento. En CI nativa, construir y probar con CGO en cada sistema y ejecutar un binario previamente construido con red deshabilitada. La prueba de solo lectura compara inventarios y hashes antes y después del análisis.

## CA-IMPLEMENTATION-001

### CHATGPT_TO_CODEX — CA-IMPLEMENTATION-001

~~~yaml
protocol: CODEATLAS_BRIDGE/1.0
request_id: CA-IMPLEMENTATION-001
phase: IMPLEMENTATION
based_on:
  - CA-RESEARCH-001
  - CA-DESIGN-001
guide: GUIA_IMPLEMENTACION_CODEATLAS_PARA_CODEX.md
goal: Implementar F0 y F1 de forma incremental; detenerse al terminar F1 para revisión.
approved_decisions:
  Q-01: Agrupación estructural inicial, no semántica.
  Q-02: Sidecar local/portable para fase posterior; no editor en F1.
  Q-03: Fixtures y proyectos reales autorizados.
  Q-04: IMPACT de grupos después de OVERVIEW.
  Q-05: Licencia pendiente; no elegir.
constraints:
  - Go como base preferida.
  - Offline-first, sin servicios remotos obligatorios.
  - TS/JS como alcance inicial.
  - Análisis estático y de solo lectura del proyecto objetivo.
  - Preservar snapshot-v1, API actual, CLI y exportadores existentes.
  - No presentar dependencias estáticas como secuencias de ejecución.
  - Sin IA/LLM ni análisis dinámico en el núcleo.
  - Dependencias nuevas solo con justificación y revisión de licencia.
execute:
  - F0_REVALIDATE
  - F1_ARCHITECTURE_PROJECTION_OVERVIEW
stop_after: F1
~~~

### CODEX_TO_CHATGPT — CA-IMPLEMENTATION-001

~~~yaml
protocol: CODEATLAS_BRIDGE/1.0
request_id: CA-IMPLEMENTATION-001
phase_result: F1
status: PARTIAL
repository:
  root: /home/andro/Desarrollo/Proyectos/Multiplatform/code-atlas
  branch: stage
  commit_before: 6a1d71cd9ea3c78d7d93f7c0c2b36bda86299f76
  commit_after: 6a1d71cd9ea3c78d7d93f7c0c2b36bda86299f76
  worktree_before: Solo ?? CODEX_BRIDGE.md, rondas anteriores
  worktree_after:
  - ' M cmd/codeatlas/main.go'
  - ' M internal/api/server.go'
  - ' M internal/webassets/files/app.js'
  - ' M internal/webassets/files/index.html'
  - ' M internal/webassets/files/style.css'
  - ?? CODEX_BRIDGE.md
  - ?? cmd/codeatlas/architecture.go
  - ?? cmd/codeatlas/architecture_test.go
  - ?? docs/arquitectura-overview.md
  - ?? internal/api/architecture.go
  - ?? internal/api/architecture_test.go
  - ?? internal/architecture/projection.go
  - ?? internal/architecture/projection_test.go
  - ?? internal/architecture/view.go
  - ?? schemas/architecture-v1.schema.json
implementation:
  summary: F0 validada. Proyección estructural directories-v1 sobre snapshot-v1, jerarquía, agregación, evidencia
    por edgeId, overview SVG, API y CLI JSON. Implementación F1 disponible para revisión.
  files_added:
  - cmd/codeatlas/architecture.go
  - cmd/codeatlas/architecture_test.go
  - docs/arquitectura-overview.md
  - internal/api/architecture.go
  - internal/api/architecture_test.go
  - internal/architecture/projection.go
  - internal/architecture/projection_test.go
  - internal/architecture/view.go
  - schemas/architecture-v1.schema.json
  files_modified:
  - cmd/codeatlas/main.go
  - internal/api/server.go
  - internal/webassets/files/app.js
  - internal/webassets/files/index.html
  - internal/webassets/files/style.css
  files_deleted: []
  dependencies_added: []
  contracts_added:
  - schemas/architecture-v1.schema.json
  - GET /api/v1/snapshots/{id}/architecture
  - codeatlas architecture
  compatibility_notes:
  - No se modificaron graph-v1 ni snapshot-v1.
  - Proyección calculada bajo demanda, sin escritura de capturas.
  - Exportación y diff existentes mantienen su código.
tests:
  commands:
  - GOCACHE=/tmp/codeatlas-go-cache GOPROXY=off GOTOOLCHAIN=local go test -count=1 ./...
  - node --test internal/webassets/diagram_test.cjs
  - node --check internal/webassets/files/app.js
  - git diff --check
  passed:
  - Suite Go completa en Linux
  - Prueba JS de geometría existente
  - Sintaxis JS y diff check
  failed:
  - Primer go test con caché predeterminada falló por sistema de archivos de solo lectura. Se corrigió usando GOCACHE
    en /tmp.
  not_run:
  - Prueba visual en navegador
  - Ejecución con red deshabilitada a nivel del sistema
  - Validación nativa Windows/macOS
  - Estudio de comprensión con proyectos reales autorizados
acceptance:
  criteria_passed:
  - Proyección desde captura v1 sin reanálisis
  - Determinismo, no mutación, ciclos, pertenencia múltiple y presupuesto en pruebas unitarias
  - API y CLI con pruebas de integración
  - Vista estructural y navegación implementadas
  - Regresión Go y geometría JS
  criteria_failed: []
  criteria_not_verified:
  - Aceptación de experiencia S-01 con usuarios y corpus real
  - Validación visual de navegación y accesibilidad
  - Offline integral y distribución nativa
  - Cobertura exhaustiva de grafos densos y límites de respuesta
measurements:
  baseline:
    go_tests: PASS en Linux antes del cambio
  new_results:
    command: go test ./internal/architecture -run '^$' -bench BenchmarkBuildStructural -benchtime=1x -benchmem
    synthetic_files:
      '100':
        ns_per_op: 1241825
        bytes_allocated_per_op: 636840
      '1000':
        ns_per_op: 15825636
        bytes_allocated_per_op: 6118520
      '5000':
        ns_per_op: 55336757
        bytes_allocated_per_op: 29893208
    limitations: Una iteración por tamaño. Bytes acumulados de asignación, no memoria pico. No incluye parseo, UI
      ni carga de snapshot.
  environment: Linux amd64, Intel i5-8250U, Go local; Node para pruebas JS
risks:
- Las agrupaciones reflejan directorios y no responsabilidades funcionales.
- La proyección completa se recalcula por solicitud; medir coste en historiales reales.
- Las listas de referencias sin resolver y sin clasificar se limitan visualmente a 100; API de exportación conserva
  las listas completas.
- El presupuesto de contribuciones es fijo y el resultado indica truncamiento.
- No se ha verificado visualmente el SVG ni la usabilidad con usuarios.
open_questions:
- Aprobar corpus autorizado y evaluación S-01 antes de aceptar la entrega.
- Confirmar si las métricas y el coste de proyección justifican caché derivada en una fase posterior.
recommendation:
  next_step: Revisión y aceptación de F1 por el propietario
  rationale: El núcleo estructural y los contratos están implementados y las pruebas locales pasan. Completar validación
    visual, offline y de corpus antes de autorizar F2.
integrity_check:
  target_project_modified: false
  destructive_git_actions: false
  preexisting_changes_preserved: true
  branch_changed: false
  dependencies_changed: false
~~~

HECHO_VERIFICADO — F0 y las pruebas locales de F1 pasaron. La proyección se consulta con codeatlas architecture --depth 2 ID. La API mantiene el namespace v1. La documentación está en docs/arquitectura-overview.md.

PENDIENTE — La aceptación completa requiere validación visual, offline aislada y evaluación con corpus autorizado. F2–F4 no se iniciaron. No se cambió de rama ni se integraron cambios en stage.

## CA-MASTER-IMPLEMENTATION-001

### CHATGPT_TO_CODEX — CA-MASTER-IMPLEMENTATION-001

~~~yaml
protocol: CODEATLAS_BRIDGE/1.0
request_id: CA-MASTER-IMPLEMENTATION-001
phase: MASTER_IMPLEMENTATION
goal: >
  Implementar y consolidar CodeAtlas como sistema local de comprensión
  progresiva del software, con ARCHITECTURE, INVESTIGATION, IMPACT y
  FLOWS, arquitectura mantenible, frontend potente y contratos trazables.
based_on:
  - CA-RESEARCH-001
  - CA-DESIGN-001
  - CA-IMPLEMENTATION-001
guide: GUIA_MAESTRA_IMPLEMENTACION_CODEATLAS_PARA_CODEX.md
product_principle: >
  Ayudar a comprender un proyecto sin obligar al desarrollador a reconstruir
  mentalmente sus relaciones una por una.
constraints:
  - Go remains the core backend and application runtime.
  - Offline-first; no mandatory remote services.
  - Target project analysis is static, read-only and non-invasive.
  - Never execute target-project code, scripts, builds or tests.
  - Preserve graph-v1, snapshot-v1, existing API, CLI and exporters.
  - Keep Module semantics unchanged.
  - Keep projections separate from the base graph.
  - Preserve provenance, certainty, evidence and unresolved states.
  - No AI/LLM in the core.
  - No runtime trace claims from static relations.
  - Minimize and audit dependencies.
  - Do not choose the product license.
  - Do not perform destructive Git operations or change branches.
  - Preserve pre-existing worktree changes.
phases:
  - F0_REVALIDATE
  - F1_ARCHITECTURE_ACCEPTANCE
  - F2_FRONTEND_ARCHITECTURE
  - F3_INVESTIGATION
  - F4_IMPACT
  - F5_ANNOTATIONS_SIDECAR
  - F6_STATIC_FLOW_CANDIDATES
  - F7_HARDENING_RELEASE_READINESS
ui_direction:
  provisional_framework: Svelte 5 + TypeScript + Vite
  provisional_graph_engine: Cytoscape.js
  alternatives_to_validate:
    - Vue 3
    - AntV G6
  required_prototype: true
  graph_adapter_required: true
stop_conditions:
  - Stop destructive or ambiguous repository operations.
  - Stop if an unresolved product decision would cause irreversible behavior.
  - Do not claim a phase complete if its acceptance evidence is missing.
  - Continue independent work when a phase is blocked, documenting the dependency.
  - Do not publish a release or choose a license.
final_deliverables:
  - Complete implementation report as specified in section 22.
  - Updated CODEX_BRIDGE.md with structured response.
  - Architecture diagrams and ADRs.
  - Updated schemas/API/CLI documentation.
  - Test and benchmark evidence.
  - Dependency and license inventory.
  - Explicit list of limitations and unverified claims.
~~~

### CODEX_TO_CHATGPT — CA-MASTER-IMPLEMENTATION-001

~~~yaml
protocol: CODEATLAS_BRIDGE/1.0
request_id: CA-MASTER-IMPLEMENTATION-001
status: PARTIAL
repository:
  root: /home/andro/Desarrollo/Proyectos/Multiplatform/code-atlas
  branch: stage
  commit_before: 6a1d71cd9ea3c78d7d93f7c0c2b36bda86299f76
  commit_after: 6a1d71cd9ea3c78d7d93f7c0c2b36bda86299f76
  worktree_before: Cambios F1 sin commit y bridge sin seguimiento
  worktree_after: &id001
  - ' M cmd/codeatlas/main.go'
  - ' M internal/api/server.go'
  - ' M internal/webassets/files/app.js'
  - ' M internal/webassets/files/index.html'
  - ' M internal/webassets/files/style.css'
  - ?? CODEX_BRIDGE.md
  - ?? cmd/codeatlas/annotations.go
  - ?? cmd/codeatlas/architecture.go
  - ?? cmd/codeatlas/architecture_test.go
  - ?? cmd/codeatlas/flow.go
  - ?? cmd/codeatlas/investigate.go
  - ?? docs/architecture/api.md
  - ?? docs/architecture/decisions/001-proyecciones.md
  - ?? docs/architecture/decisions/002-frontend.md
  - ?? docs/architecture/decisions/003-grupos.md
  - ?? docs/architecture/decisions/004-contratos.md
  - ?? docs/architecture/dependencies.md
  - ?? docs/architecture/domain-model.md
  - ?? docs/architecture/frontend.md
  - ?? docs/architecture/overview.md
  - ?? docs/arquitectura-overview.md
  - ?? docs/informe-implementacion-maestra.md
  - ?? docs/offline.md
  - ?? docs/performance.md
  - ?? docs/security.md
  - ?? docs/testing.md
  - ?? docs/user-guide.md
  - ?? internal/annotations/file.go
  - ?? internal/annotations/sidecar.go
  - ?? internal/annotations/sidecar_test.go
  - ?? internal/api/architecture.go
  - ?? internal/api/architecture_test.go
  - ?? internal/api/flows.go
  - ?? internal/api/investigation.go
  - ?? internal/architecture/projection.go
  - ?? internal/architecture/projection_test.go
  - ?? internal/architecture/view.go
  - ?? internal/flows/candidate.go
  - ?? internal/flows/candidate_test.go
  - ?? internal/investigation/query.go
  - ?? internal/investigation/query_test.go
  - ?? internal/webassets/files/graph-adapter.js
  - ?? schemas/annotations-v1.schema.json
  - ?? schemas/architecture-v1.schema.json
  - ?? schemas/flows-v1.schema.json
  - ?? schemas/investigation-v1.schema.json
phases:
  F0: DONE
  F1: PARTIAL
  F2: BLOCKED
  F3: PARTIAL
  F4: PARTIAL
  F5: PARTIAL
  F6: PARTIAL
  F7: PARTIAL
facts:
- Proyección estructural existente ampliada con adaptador SVG.
- Investigación e impacto usan índices del grafo y explican caminos.
- Sidecar valida identidad y jerarquía, con CLI de lectura y escritura exclusiva.
- Flujos candidatos por exports y CALLS disponibles en API, CLI y UI.
decisions:
- Conservar Go, graph-v1 y snapshot-v1.
- No añadir dependencias ni seleccionar licencia.
- Mantener SVG hasta comparar prototipos reales.
blockers:
- phase: F2
  reason: Paquetes Svelte/Vue/Cytoscape/G6/Vite no disponibles en caché npm. La revisión automática rechazó consultar
    npm externo por riesgo de recursos web prohibidos por AGENTS.md.
  resolution: Solicitar autorización explícita para acceso de desarrollo o proporcionar paquetes locales auditados.
    No se realizó un bypass.
pending:
- Validación visual y accesibilidad en navegador.
- Integración de sidecar en proyección y reconciliación UI.
- Detectores de frameworks, ramas y evaluación con corpus autorizado.
- Prueba offline aislada y validación nativa Windows/macOS.
- Mediciones de memoria pico, latencias y bundle de frameworks.
tests:
  passed:
  - GOCACHE=/tmp/codeatlas-go-cache GOPROXY=off GOTOOLCHAIN=local go test -count=1 ./...
  - go vet ./... con mismo entorno
  - go test -race ./internal/architecture ./internal/investigation ./internal/flows ./internal/annotations
  - node --test internal/webassets/diagram_test.cjs
  - node --check para app.js y graph-adapter.js
  - 'go build y doctor: gramáticas OK'
  - git diff --check
  limitations:
  - 'unshare --net: Operation not permitted'
  - 'Servidor real loopback: socket operation not permitted; Firefox headless terminó 139'
  - HTTP probado con httptest
measurements: Benchmark sintético de F1 previo en bridge. Nuevas métricas de rendimiento y precisión NOT MEASURED.
files_changed: *id001
dependencies_added: []
dependencies_updated: []
files_deleted: []
integrity_check:
  branch_changed: false
  commits_created: false
  destructive_actions: false
  preexisting_changes_preserved: true
  target_project_modified: false
report: docs/informe-implementacion-maestra.md
recommendation: Resolver F2 y validar visual/offline antes de aceptar las fases. Mantener el trabajo independiente
  realizado para revisión.
~~~

Informe técnico completo en docs/informe-implementacion-maestra.md. Estado global PARTIAL.

## CA-MASTER-IMPLEMENTATION-001 · Continuación autorizada

### CODEX_TO_CHATGPT — CA-MASTER-IMPLEMENTATION-001

~~~yaml
protocol: CODEATLAS_BRIDGE/1.0
request_id: CA-MASTER-IMPLEMENTATION-001
status: PARTIAL
continuation: true
repository:
  root: /home/andro/Desarrollo/Proyectos/Multiplatform/code-atlas
  branch: stage
  commit_before: 6a1d71cd9ea3c78d7d93f7c0c2b36bda86299f76
  commit_after: 6a1d71cd9ea3c78d7d93f7c0c2b36bda86299f76
phases:
  F0: DONE
  F1: PARTIAL
  F2: DONE
  F3: PARTIAL
  F4: PARTIAL
  F5: DONE
  F6: PARTIAL
  F7: PARTIAL
facts:
- La autorización del usuario permitió instalar dependencias de desarrollo desde npm.
- Svelte 5 y Cytoscape integrados en /modern/ con recursos embebidos. Vue y G6 disponibles en el prototipo.
- Investigación con ranking, impacto, revisión humana y reconciliación disponibles en CLI, API y UI.
- Los grupos aceptados conservan identidad, origen, pertenencia y evidencia. Los snapshots permanecen inmutables.
- Flujos candidatos incluyen señales de registro, operaciones y contextos léxicos.
- Corpus sintético etiquetado con 6/6 llamadas esperadas y cuatro referencias sin resolver.
decisions:
- Svelte por tamaño de componente de referencia y continuidad de la dirección provisional. Vue obtuvo menores medianas en el prototipo.
- Cytoscape por tiempos y tamaño observados. La UI clásica permanece disponible.
- Dependencias fijadas con lockfile e inventario de licencias. Sin servicios remotos durante ejecución.
tests:
  passed:
  - go test -count=1 ./... y go vet ./... con GOPROXY=off
  - go test -race de architecture, investigation, flows, annotations, api y graph
  - npm run check, npm test, npm run build y npm run measure:framework
  - Firefox con teclado, búsqueda, impacto, flujo, revisión y restablecimiento
  - Firefox con cuatro combinaciones, tamaños 6/100/500 y CSP sin infracciones observadas
  - PSS muestreado de Firefox en cuatro procesos independientes
  - npm ci --offline con caché preparada en Linux
  - go build, doctor, pruebas JS clásicas y git diff --check
  limitations:
  - unshare --net fue rechazado por el entorno
  - Sin builds nativos Windows/macOS ni evaluación con corpus real y usuarios
  - PSS incluye Firefox y ambos frameworks del prototipo
measurements:
  frontend: docs/architecture/frontend-benchmark.json
  memory: docs/architecture/frontend-memory.jsonl
  methodology: docs/performance.md
pending:
- Validación nativa Windows y macOS y red completamente aislada.
- Evaluación de relevancia y accesibilidad con usuarios y corpus real autorizado.
- Ampliar resolución dinámica y cobertura de impacto de grupos más allá del límite de 32 miembros iniciales.
dependencies_added:
- svelte 5.64.0
- vue 3.5.49
- cytoscape 3.35.1
- '@antv/g6 5.1.1'
- vite 7.3.1
- '@sveltejs/vite-plugin-svelte 6.2.4'
- '@vitejs/plugin-vue 6.0.1'
- typescript 5.9.3
- svelte-check 4.3.4
files_changed:
  - ".gitignore"
  - "README.md"
  - "cmd/codeatlas/main.go"
  - "internal/analyzer/analyze_test.go"
  - "internal/analyzer/extract.go"
  - "internal/analyzer/resolve.go"
  - "internal/api/server.go"
  - "internal/domain/graph.go"
  - "internal/graph/index.go"
  - "internal/webassets/files/app.js"
  - "internal/webassets/files/index.html"
  - "internal/webassets/files/style.css"
  - "schemas/graph-v1.schema.json"
  - "CODEX_BRIDGE.md"
  - "cmd/codeatlas/annotations.go"
  - "cmd/codeatlas/architecture.go"
  - "cmd/codeatlas/architecture_test.go"
  - "cmd/codeatlas/flow.go"
  - "cmd/codeatlas/investigate.go"
  - "docs/architecture/api.md"
  - "docs/architecture/decisions/001-proyecciones.md"
  - "docs/architecture/decisions/002-frontend.md"
  - "docs/architecture/decisions/003-grupos.md"
  - "docs/architecture/decisions/004-contratos.md"
  - "docs/architecture/decisions/005-dependencias-frontend.md"
  - "docs/architecture/dependencies.md"
  - "docs/architecture/domain-model.md"
  - "docs/architecture/frontend-benchmark.json"
  - "docs/architecture/frontend-memory.jsonl"
  - "docs/architecture/frontend.md"
  - "docs/architecture/overview.md"
  - "docs/arquitectura-overview.md"
  - "docs/informe-implementacion-maestra.md"
  - "docs/offline.md"
  - "docs/performance.md"
  - "docs/security.md"
  - "docs/testing.md"
  - "docs/user-guide.md"
  - "fixtures/acceptance/package.json"
  - "fixtures/acceptance/reference.json"
  - "fixtures/acceptance/src/async.js"
  - "fixtures/acceptance/src/routes.ts"
  - "fixtures/acceptance/src/service.ts"
  - "frontend/THIRD_PARTY.md"
  - "frontend/index.html"
  - "frontend/package-lock.json"
  - "frontend/package.json"
  - "frontend/prototype.html"
  - "frontend/scripts/licenses.mjs"
  - "frontend/scripts/measure-size.mjs"
  - "frontend/src/Annotations.svelte"
  - "frontend/src/App.svelte"
  - "frontend/src/GraphView.svelte"
  - "frontend/src/api.ts"
  - "frontend/src/graph/cytoscape.ts"
  - "frontend/src/graph/g6.ts"
  - "frontend/src/graph/mount.ts"
  - "frontend/src/graph/project.ts"
  - "frontend/src/graph/types.ts"
  - "frontend/src/main.ts"
  - "frontend/src/measure/Panel.svelte"
  - "frontend/src/measure/svelte.ts"
  - "frontend/src/measure/vue.ts"
  - "frontend/src/modules.d.ts"
  - "frontend/src/prototype/Prototype.svelte"
  - "frontend/src/prototype/fixture.ts"
  - "frontend/src/prototype/main.ts"
  - "frontend/src/prototype/vue.ts"
  - "frontend/src/style.css"
  - "frontend/tests/firefox-smoke.mjs"
  - "frontend/tests/project.test.mjs"
  - "frontend/tsconfig.json"
  - "frontend/vite.config.ts"
  - "frontend/vite.measure.config.ts"
  - "internal/acceptance/acceptance_test.go"
  - "internal/annotations/file.go"
  - "internal/annotations/reconcile.go"
  - "internal/annotations/reconcile_test.go"
  - "internal/annotations/sidecar.go"
  - "internal/annotations/sidecar_test.go"
  - "internal/api/annotations.go"
  - "internal/api/annotations_test.go"
  - "internal/api/architecture.go"
  - "internal/api/architecture_test.go"
  - "internal/api/flows.go"
  - "internal/api/investigation.go"
  - "internal/architecture/annotations.go"
  - "internal/architecture/annotations_test.go"
  - "internal/architecture/projection.go"
  - "internal/architecture/projection_test.go"
  - "internal/architecture/view.go"
  - "internal/flows/candidate.go"
  - "internal/flows/candidate_test.go"
  - "internal/investigation/query.go"
  - "internal/investigation/query_test.go"
  - "internal/webassets/files/frontend-licenses.txt"
  - "internal/webassets/files/graph-adapter.js"
  - "internal/webassets/files/modern/assets/cytoscape-QXjAWzV7.js"
  - "internal/webassets/files/modern/assets/g6-CMAsk2CD.js"
  - "internal/webassets/files/modern/assets/index-CL2AccPd.js"
  - "internal/webassets/files/modern/assets/prototype-BZhNBxkO.js"
  - "internal/webassets/files/modern/assets/style-CJ0tSxth.css"
  - "internal/webassets/files/modern/assets/style-sdmsIuHY.js"
  - "internal/webassets/files/modern/index.html"
  - "internal/webassets/files/modern/prototype.html"
  - "schemas/annotations-v1.schema.json"
  - "schemas/architecture-v1.schema.json"
  - "schemas/flows-v1.schema.json"
  - "schemas/investigation-v1.schema.json"
files_deleted: []
integrity_check:
  branch_changed: false
  commits_created: false
  preexisting_changes_preserved: true
  target_project_modified: false
  published: false
report: docs/informe-implementacion-maestra.md
recommendation: Completar las verificaciones de plataforma, aislamiento y evaluación de usuarios antes de aceptar el release.
~~~

Informe actualizado en docs/informe-implementacion-maestra.md.

## Registro Git · CA-MASTER-IMPLEMENTATION-001

~~~yaml
protocol: CODEATLAS_BRIDGE/1.0
request_id: CA-MASTER-IMPLEMENTATION-001
status: PARTIAL
task_branch: task/ca-master-implementation
base: 6a1d71cd9ea3c78d7d93f7c0c2b36bda86299f76
commits:
- "80cedbd feat: add architecture investigation impact and review services"
- "faecef6 feat: integrate local Svelte and Cytoscape explorer"
- "1f521bd test: add labeled static analysis acceptance corpus"
- 'docs: record master implementation and verification results'
integration: merge local en stage después de las pruebas
published: false
main_modified: false
~~~

## CODEX_TO_CHATGPT — CA-VERIFICATION-GUIDE-001

~~~yaml
protocol: CODEATLAS_BRIDGE/1.0
request_id: CA-VERIFICATION-GUIDE-001
related_request: CA-MASTER-IMPLEMENTATION-001
status: PARTIAL
task_branch: task/ca-guia-verificacion-gpt
base: e96c416
deliverables:
  - docs/guia-verificacion-codeatlas.md
  - docs/mensaje-para-gpt-verificacion.md
verified:
  - go test -count=1 ./... y go vet ./... con GOPROXY=off y GOTOOLCHAIN=local
  - Pruebas race de arquitectura, investigación, flujos, anotaciones, API y grafo
  - Prueba JS clásica y frontend check y test sin errores
  - CLI con fixture sintético y doctor correctos
  - Firefox local con navegación por teclado, impacto, flujo y revisión correctos
  - Cuatro combinaciones del prototipo verificadas en Firefox
  - npm ci offline con caché preparada y reconstrucción idéntica de recursos embebidos
  - Corpus sintético con precisión 6/6, recall 6/6 y cuatro llamadas sin resolver
pending:
  - Builds nativos Windows y macOS
  - Aislamiento completo de red y evaluación con usuarios y corpus real autorizado
  - Resolución dinámica y límite de impacto por grupo
  - Decisión del propietario sobre licencia del producto
decisions:
  - La guía incluye comandos reproducibles y criterios S-01 a S-05
  - Se documentó el flujo de trabajo exclusivo en ramas de tarea en AGENTS.md
  - Los merges locales a stage se realizan después de verificar la rama de tarea
recommendation: Revisar el mensaje para GPT y priorizar los criterios pendientes con evidencia.
published: false
main_modified: false
~~~
