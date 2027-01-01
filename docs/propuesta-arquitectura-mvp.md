# CodeAtlas · Propuesta de ingeniería del MVP

**Lectura:** documento de planificación del MVP. Para el orden actual consulta el [índice por etapas](README.md).

**Estado:** alcance aprobado con ajuste para excluir C# del MVP.  
**Base:** CodeAtlas_Plan_MVP.md y encargo del responsable del proyecto.  
**Alcance de esta entrega:** diseño y planificación de tareas. La implementación se gestionará por tareas.

## 1. Objetivo y límites

Aplicación de escritorio en forma de ejecutable CLI con servidor web local. Recibe una carpeta, obtiene un grafo estático trazable y permite explorarlo, exportarlo y comparar capturas. Funciona sin red durante su ejecución en Windows, Linux y macOS. No ejecuta código, tareas, compiladores, gestores de paquetes ni pruebas del proyecto inspeccionado. No escribe en sus fuentes ni en sus directorios de configuración.

### Incluido

- Descubrimiento independiente de Git de archivos TypeScript (.ts, .tsx) y JavaScript (.js, .jsx, .mjs, .cjs), configuración TS y manifiestos de paquetes.
- Extracción sintáctica de declaraciones, imports/exports, referencias de módulos y símbolos y llamadas resolubles.
- Grafo unificado con evidencia, ubicación y estado de resolución; dependencias externas, ciclos y consultas de impacto.
- Exploración incremental por proyecto, archivo y símbolo; búsqueda, filtros, inspección de evidencia y comparación visual.
- Snapshots inmutables locales, comparación estructural y exportación JSON, GraphML, DOT y Mermaid.
- Configuración declarativa, límites de recursos, diagnósticos y distribución para los tres sistemas operativos.

### Límites explícitos

Tree-sitter aporta árboles sintácticos. El MVP no reproduce los compiladores de TypeScript ni evalúa proyectos. Las llamadas con tipos ambiguos, reflexión, despacho dinámico, alias no soportados y configuración calculada pueden quedar sin resolver. Las entidades de base de datos y tablas solo se incluirán si existe evidencia declarativa explícita, como anotaciones reconocidas. Su ausencia no implica ausencia de tablas. Se excluye la inspección general de SQL y de esquemas de bases de datos.

Los elementos sin entradas se mostrarán como «sin referencias entrantes observadas» con alcance y limitaciones. No se clasifican como código muerto. La consulta de impacto identifica caminos de dependencia observados y presenta sus estados, sin garantizar impacto en ejecución.

### Futuro

Análisis semántico con compiladores y modelos de tipos, C#/.NET y MSBuild, detección específica de inyección de dependencias, resolución avanzada de paquetes y bundlers, análisis de ejecución, plugins externos, servidores MCP, colaboración, bases de datos de grafos, edición de fuentes y lenguajes adicionales. SVG queda como posible exportación futura. La caché incremental de resolución completa se evalúa tras medir el MVP.

## 2. Arquitectura propuesta

Monolito modular en Go. Un proceso local aloja CLI, aplicación y servidor HTTP ligado a loopback. La interfaz utiliza HTML, CSS, JavaScript y SVG empaquetados. El modelo del grafo es independiente de la interfaz y de los árboles de sintaxis.

Flujo de análisis

1. La aplicación valida la raíz y las opciones y crea un contexto cancelable.
2. El descubridor inventaría archivos y metadatos de proyecto con orden estable y límites.
3. Los adaptadores reciben bytes de archivos permitidos, generan declaraciones y referencias pendientes y registran diagnósticos.
4. El resolvedor construye índices por proyecto, módulo y símbolo. Resuelve contra esos índices y clasifica la certeza.
5. El constructor valida el grafo y crea índices de adyacencia.
6. El almacén guarda un snapshot completo de manera atómica fuera del proyecto.
7. Consultas, comparación y exportadores consumen snapshots validados.

La interfaz inicia análisis mediante la capa de aplicación y consulta resultados mediante API local. La CLI usa la misma capa. El almacén no depende de HTTP. Los adaptadores no conocen la interfaz ni escriben en disco.

### Dependencias entre módulos

- `domain` contiene tipos y reglas invariantes, sin dependencias de infraestructura.
- `scanner` produce inventarios a partir de una raíz de solo lectura.
- `analyzer` y sus adaptadores producen resultados sintácticos mediante un contrato común. El registro interno selecciona adaptadores compilados.
- `resolver` consume resultados e inventario y produce relaciones y referencias sin resolver.
- `graph` valida y consulta el grafo; no analiza sintaxis.
- `snapshot` y `storage` gestionan formato, integridad y persistencia.
- `diff` compara grafos compatibles y `exporter` los transforma.
- `application` coordina los servicios; `api` y `cmd` son puntos de entrada.

Las dependencias se inyectan desde el punto de composición. Las interfaces se declaran junto al consumidor cuando aporten sustitución o pruebas. Ningún módulo de dominio importa adaptadores concretos.

## 3. Modelo de dominio

### Entidades

| Entidad | Campos principales | Regla |
| --- | --- | --- |
| ProjectScope | identificador lógico, raíz relativa, tipo, nombre | Un proyecto puede pertenecer a una solución y tener archivos compartidos. |
| Node | id, kind, name, qualifiedName, language, scopeId, location, metadata | Tipos Project, Module, File, Namespace, Class, Interface, Method, Function, Property, Variable, Type, Enum y ExternalDependency. Table queda para una extensión futura. |
| Edge | id, sourceId, targetId opcional, kind, resolution, confidence, evidence[] | Toda relación requiere origen y evidencia; el destino puede faltar en una referencia no resuelta. |
| Evidence | filePath, range, detector, ruleVersion, basis, reason | Ubicación de una declaración o referencia concreta; basis distingue observación sintáctica de inferencia. |
| SourceRange | startByte, endByte, startLine, startColumn, endLine, endColumn | Intervalo de bytes UTF-8 semiabierto; líneas y columnas desde 1, columnas medidas en bytes. |
| Diagnostic | code, severity, filePath opcional, range opcional, message | Los fallos parciales quedan visibles en el snapshot. |
| FileRecord | path, language, contentHash, size, status | Ruta relativa normalizada y hash SHA-256 de bytes leídos. |
| Snapshot | schemaVersion, id, createdAt, analyzerVersion, grammarVersions, configHash, inventoryHash, gitCommit opcional, completeness, graph, diagnostics | Inmutable tras escritura; fecha UTC y procedencia explícita. |
| Comparison | beforeId, afterId, compatibility, added, removed, changed | Compara por identidad estable y comunica incompatibilidades. |

Los rangos se calculan sobre los bytes originales, incluidos BOM y saltos CRLF. Se admiten fuentes UTF-8; codificaciones no soportadas producen diagnóstico. Las ubicaciones de configuración también apuntan a archivos y rangos. Los nodos tienen ubicación de declaración cuando existe. Los nodos externos derivados de un manifiesto apuntan a su declaración. Los nodos sintéticos, como una referencia sin destino, llevan procedencia explícita en la evidencia asociada.

### Relaciones y certeza

Tipos iniciales `CONTAINS`, `IMPORTS`, `EXPORTS`, `REFERENCES`, `CALLS`, `IMPLEMENTS`, `EXTENDS`, `PROJECT_REFERENCES` y `DEPENDS_ON`. Una relación específica tiene prioridad sobre una general derivada. Las relaciones derivadas conservan la evidencia y la regla de derivación.

| Estado | Confianza | Criterio |
| --- | --- | --- |
| confirmed | high | Declaración explícita o destino único justificable dentro del alcance soportado. |
| probable | medium o low | Candidato único heurístico o inferencia documentada con incertidumbre. |
| unresolved | unknown | No hay destino inequívoco. Se conserva el texto mínimo del identificador y los candidatos si existen. |

Un import observado confirma la existencia de la declaración sintáctica, pero su destino puede seguir sin resolverse. Un `CALLS` solo se confirma cuando el destino estático está identificado dentro de las reglas admitidas. La resolución no garantiza el destino dinámico. En caso de sobrecargas, múltiples candidatos o código incompleto se conserva la incertidumbre. Los candidatos no se convierten en destinos confirmados. Las referencias sin destino se almacenan con targetId nulo y quedan visibles en el inspector; los exportadores las representan mediante un nodo auxiliar explícito cuando el formato exige extremos.

### Identidad y estabilidad

Las rutas son relativas a la raíz, con separador `/` y capitalización preservada. Se rechazan colisiones de rutas según el sistema de archivos. Los identificadores se derivan de claves canónicas versionadas mediante SHA-256, con prefijo de tipo. El nodo archivo usa ruta relativa; el símbolo usa proyecto lógico, ruta, nombre cualificado, tipo y firma sintáctica normalizada cuando corresponda. Los duplicados indistinguibles se desambiguan con un ordinal determinista y se documenta su menor estabilidad. Las declaraciones de módulos se agrupan por su ámbito y ruta.

La clave de arista incluye tipo, origen, destino o referencia normalizada y sitio lógico cuando corresponda. Varias evidencias del mismo hecho se agrupan y ordenan. El identificador evita marcas de tiempo y números de línea cuando sea posible. Renombrar o mover archivos puede producir altas y bajas. Una modificación de posición solo cambia evidencia, salvo desambiguación de duplicados. Las claves completas se verifican ante colisiones de hash.

### Invariantes

- Cada extremo no nulo existe; cada relación tiene al menos una evidencia válida y una certeza coherente.
- Las rutas y rangos son relativos, válidos y no permiten escapar de la raíz.
- Los resultados se ordenan de forma determinista. Fechas e identificadores de snapshot quedan fuera del contenido canónico del grafo.
- El grafo puede ser parcial y debe comunicarlo. Ningún fallo silencioso equivale a ausencia de dependencia.

## 4. Contratos entre módulos

Los nombres siguientes describen contratos propuestos. Sus firmas Go definitivas se fijarán al aprobar el diseño.

| Puerto | Entrada | Salida y garantías |
| --- | --- | --- |
| Discover | contexto, raíz, reglas de exclusión y límites | Inventory ordenado, diagnósticos y estado de completitud. Solo lectura. |
| Analyze | contexto, FileRecord y bytes, contexto declarativo de proyecto | FileAnalysis con declaraciones, referencias pendientes, rangos y diagnósticos. No recibe rutas de escritura. |
| Resolve | inventario y resultados de análisis | nodos, aristas y diagnósticos de resolución; no consulta la red ni ejecuta herramientas. |
| BuildGraph | nodos y aristas | grafo validado e índices, o error de invariantes. |
| Query | snapshot, filtros, límites y cursor | subgrafo o lista paginada, estado de truncamiento y evidencia. |
| Save / Load | snapshot validado / identificador | escritura atómica / snapshot validado o error tipado. |
| Compare | dos snapshots y política de compatibilidad | diferencias de nodos y aristas, cambios de atributos y evidencia, advertencias. |
| Export | grafo o subgrafo, formato y escritor | salida determinista o error de formato/escritura. |
| Scan | raíz y opciones validadas | identificador de ejecución, progreso, resultado o cancelación. |

El registro de adaptadores expone extensiones, versión y capacidades. TS/JS se registran en compilación. Añadir un lenguaje requiere un adaptador y sus pruebas, sin modificar el dominio. La resolución específica de lenguaje se encapsula en el adaptador o en un colaborador registrado; el resolvedor común coordina índices. La interfaz entre adaptador y resolvedor utiliza referencias pendientes con ámbito léxico, clase de referencia y nombre textual mínimo. No se exponen punteros ni nodos Tree-sitter fuera del adaptador. Cada recurso nativo se libera al terminar su uso.

Los errores distinguen entrada inválida, archivo inaccesible, límite, cancelación, incompatibilidad y fallo interno. Los errores recuperables de archivo producen diagnósticos y resultado parcial. Un grafo inválido o un fallo de persistencia impide publicar un snapshot válido.

## 5. Análisis por ecosistema
### TypeScript y JavaScript

Leer tsconfig y package.json como datos, admitiendo comentarios y comas finales en tsconfig mediante un lector limitado y probado. Resolver imports relativos, extensiones y archivos index con reglas documentadas. Reconocer imports/exports, reexports simples, clases, interfaces, funciones y métodos. Identificar dependencias externas declaradas. Distinguir importaciones de tipo de importaciones de valor.

Admitir un subconjunto explícito de `baseUrl` y `paths` con patrones simples. Marcar como no soportadas las configuraciones heredadas o reglas de resolución que no puedan resolverse estáticamente. No ejecutar scripts, cargar configuraciones JavaScript ni consultar registros de paquetes. Imports dinámicos literales se pueden identificar con etiqueta específica; expresiones calculadas quedan sin resolver. Las reglas avanzadas de package exports y condiciones quedan fuera del alcance inicial.

### Ciclos e impacto

Usar componentes fuertemente conexas sobre relaciones seleccionadas y extremos resueltos. Mostrar qué tipos y niveles se incluyeron; una autoarista cuenta como ciclo. Excluir relaciones de contención del cálculo de dependencias por defecto. La consulta de impacto recorre aristas entrantes con profundidad y límites configurables, evitando repetir nodos. Mostrar el camino, su evidencia y la certeza más débil del recorrido. Las relaciones probables se incluyen solo cuando el usuario las habilita.

## 6. Seguridad y operación offline

Se requiere Go 1.25 o posterior para confinar lecturas y publicar snapshots mediante os.Root.Rename. Se comprueban los componentes de ruta y se rechazan los enlaces observados. La raíz de análisis se abre en modo lectura. No seguir enlaces simbólicos ni puntos de reanálisis por defecto. Excluir directorios de control de versiones, dependencias instaladas y salidas de compilación como `node_modules`, `bin`, `obj`, `dist` y `build` mediante reglas configurables. No interpretar archivos de configuración como instrucciones ejecutables. Validar rutas antes de abrir y evitar escapes de raíz, incluyendo cambios de enlaces entre comprobación y apertura. Aplicar límites de tamaño de archivo, número de archivos, concurrencia y tiempo de análisis. Mostrar archivos omitidos.

El almacén se ubica por defecto en el directorio de datos de usuario del sistema, separado de la raíz inspeccionada. Permitir elegir otro destino externo y rechazar destinos dentro del árbol analizado. Esto ajusta el ejemplo del plan que proponía `.codeatlas/` dentro del proyecto para cumplir la restricción de no modificación. Las exportaciones también se escriben fuera de la raíz por defecto y se valida su destino. No crear archivos de configuración en el proyecto.

El servidor escucha solo en loopback, usa un puerto disponible y valida Host y Origin cuando corresponda. Las operaciones de escritura o análisis requieren un token de sesión no predecible, protección contra solicitudes cruzadas y validación de entradas. No habilitar CORS abierto. Servir recursos locales empaquetados, aplicar una política de contenido restrictiva y escapar datos del proyecto antes de mostrarlos. No exponer archivos arbitrarios por HTTP. La acción de localizar código devuelve ruta y rango; no ejecuta comandos ni editores externos.

Git es opcional. En el MVP se omite la invocación de Git y se deja el commit vacío si no se dispone de metadatos locales fiables. Una futura lectura segura de metadatos puede incorporarse sin afectar el análisis. No se requiere conectividad, telemetría ni actualización automática.

## 7. Persistencia y comparación

Formato JSON versionado y comprimido con GZIP para snapshots. La biblioteca estándar cubre serialización, compresión y hashes. Un índice local reconstruible enumera snapshots por identificador, fecha y raíz lógica. Se escribe a un archivo temporal en el mismo volumen, se sincroniza cuando corresponda y se renombra al destino final. Se contemplan diferencias de reemplazo de archivos en Windows. Tras una interrupción se ignoran o limpian temporales y se puede reconstruir el índice. No se sobrescriben snapshots existentes.

Cada snapshot contiene versión de esquema, versiones de analizador y gramáticas, hash de configuración efectiva, inventario de hashes, grafo y diagnósticos. El contenido canónico se ordena y excluye marcas temporales del hash de contenido. No se guardan copias de fuentes; los nombres y ubicaciones también pueden ser sensibles y deben tratarse como datos locales del usuario.

La comparación exige esquemas compatibles y raíces lógicas asociadas por el usuario. Compara por ID y distingue altas, bajas, cambios de atributos y cambios de evidencia. Cambios de configuración o versión de analizador/gramática se indican como posibles cambios de cobertura. Si el esquema es incompatible se rechaza la comparación hasta disponer de una migración explícita. Un snapshot parcial genera advertencia visible. No se infieren renombrados en el MVP.

El primer análisis recorre todos los archivos elegibles. Una caché futura podrá reutilizar extracción por hash de contenido, versión de gramática, extractor y configuración. Aun con extracción reutilizada, se reconstruye la resolución global para evitar aristas obsoletas cuando cambian otros archivos. La caché será descartable.

## 8. Interfaz y API

La interfaz ofrece árbol de proyectos y archivos, lienzo SVG con zoom y desplazamiento, inspector de nodos y relaciones, búsqueda y filtros por lenguaje, tipo y certeza. La carga comienza a nivel de proyecto y se expande por selección. Se agrupan aristas al agregar nodos y se conserva acceso a sus evidencias originales. Se limita el número de elementos por vista y se indica truncamiento. La interfaz consulta por páginas y conserva respuesta de progreso sin bloquearse.

API propuesta con prefijo `/api/v1`

| Operación | Ruta |
| --- | --- |
| Iniciar análisis | POST /scans |
| Consultar progreso | GET /scans/{id} |
| Cancelar | POST /scans/{id}/cancel |
| Listar y consultar capturas | GET /snapshots y GET /snapshots/{id} |
| Buscar nodos | GET /snapshots/{id}/nodes?query=... |
| Consultar vecindad | GET /snapshots/{id}/neighbors?node=... |
| Consultar ciclos | GET /snapshots/{id}/cycles |
| Comparar | GET /diff?before=...&after=... |
| Exportar | GET /snapshots/{id}/export?format=... |

Las rutas aceptan límites validados y devuelven errores estructurados. La raíz se indica mediante una ruta local explícita y se valida en el servidor. La API solo opera sobre raíces y snapshots autorizados por la sesión local. El servidor no permite descargar rutas arbitrarias. El progreso puede consultarse periódicamente; no se requiere WebSocket. La CLI incluye scan para inventario y analyze para el grafo estático. Se prevén serve, export, diff, stats y validate. Los comandos comparten las mismas reglas y devuelven códigos de salida documentados.

## 9. Interoperabilidad

JSON será la representación canónica versionada. GraphML incluirá declaraciones de claves y escape XML. DOT escapará identificadores y etiquetas. Mermaid utilizará identificadores seguros y etiquetas escapadas para diagramas dirigidos. GraphML, DOT y Mermaid incluirán tipo y certeza, además de una referencia a evidencia cuando el formato lo permita. JSON conservará toda la información. Las referencias no resueltas tendrán nodos auxiliares identificados como tales. Las exportaciones de subgrafos indicarán su alcance. Ningún formato requiere instalar Graphviz o Mermaid para producirse.

## 10. Decisiones tecnológicas propuestas

| ADR | Decisión | Alternativas y coste |
| --- | --- | --- |
| 01 | Go y monolito modular | Rust añade complejidad de adopción; Python requiere gestionar distribución del entorno. Go cubre HTTP, JSON, archivos y concurrencia con su biblioteca estándar. |
| 02 | Tree-sitter con binding Go y gramáticas TypeScript y JavaScript | Requisito de análisis sintáctico de TS y JS. Un parser propio elevaría el coste de mantenimiento. Los compiladores aportarían semántica, pero requieren más integración y quedan fuera del MVP. |
| 03 | CGO y artefactos nativos por plataforma | El binding elegido utiliza recursos C. Se necesitan compiladores C compatibles durante la construcción. La distribución debe evitar exigir compilador al usuario. Se validarán binarios y bibliotecas de ejecución en una matriz nativa. |
| 04 | JSON y GZIP | Persistencia sencilla, portable y auditable. SQLite sería candidato si las mediciones muestran problemas de volumen o consultas. Se asume carga de snapshots en memoria. |
| 05 | HTTP estándar y recursos web embebidos con embed | Evita servidor externo y cadena de herramientas frontend. SVG y JavaScript propios requieren controlar la complejidad y medir rendimiento. |
| 06 | Registro interno de adaptadores | Permite extensibilidad en compilación. Plugins dinámicos añaden riesgos de ABI y distribución y se excluyen. |
| 07 | Almacén externo de usuario | Preserva la integridad del proyecto. Exige asociar cada raíz con su historial local y documentar ubicación y borrado. |
| 08 | Resolución estática conservadora | Prioriza evidencia y reproducibilidad. No ofrece equivalencia semántica con compiladores ni cobertura total de llamadas. |

### Dependencias externas previstas

Solo el binding Go de Tree-sitter, su runtime y las gramáticas oficiales necesarias para TypeScript y JavaScript. Las gramáticas TS y TSX se tratarán como lenguajes de parsing distintos. Las dependencias transitivas, licencias y versiones exactas se auditarán antes de fijarlas. Se comprobarán compatibilidad ABI, licencias y avisos de cada paquete y de su código incorporado. La selección concreta se aprobará en la prueba de distribución. No se incorporan bibliotecas de UI, base de datos, grafos ni YAML en esta propuesta. La configuración del MVP será JSON validado y opciones CLI. Se leerá desde una ruta explícita externa o desde la configuración de usuario, sin crear archivos en el proyecto. Se elige JSON frente a YAML para evitar otra dependencia y aprovechar encoding/json.

Las fuentes y dependencias necesarias para construir se fijarán y conservarán en el entorno de construcción o repositorio según la política de distribución aprobada. Las compilaciones reproducibles sin red requieren disponer previamente de toolchains y dependencias. Las versiones se fijarán antes de implementar.

### Registro inicial de dependencias

| Componente | Necesidad y alternativa | Distribución y licencia |
| --- | --- | --- |
| go-tree-sitter | API Go para el parser; mantener un binding propio duplicaría trabajo de integración. | CGO, licencia MIT en el repositorio consultado. Depende de go-pointer en el módulo consultado. |
| Tree-sitter runtime | Motor de parsing requerido por el binding. | Código C, MIT en el repositorio consultado. Se verificará cómo lo incorpora la versión fijada del binding. |
| tree-sitter-typescript | Gramáticas TypeScript y TSX. | Código nativo, MIT en el repositorio consultado. |
| tree-sitter-javascript | Gramática JavaScript y JSX. | Código nativo, MIT en el repositorio consultado. |

El módulo consultado declara también gramáticas de ejemplo y dependencias de pruebas. Se verificará el conjunto real de módulos y paquetes enlazados al binario y se inventariarán las dependencias transitivas y sus licencias al fijar versiones. No se instalarán gramáticas ajenas al alcance como parte del producto. Las versiones fijadas constan en go.mod y go.sum. Las licencias se conservan en third_party/licenses. La validación nativa completa sigue pendiente.

### Fuentes técnicas consultadas

- [Binding Go de Tree-sitter](https://github.com/tree-sitter/go-tree-sitter) y [manifiesto de módulos](https://github.com/tree-sitter/go-tree-sitter/blob/master/go.mod).
- [Gramáticas TypeScript](https://github.com/tree-sitter/tree-sitter-typescript) y [JavaScript](https://github.com/tree-sitter/tree-sitter-javascript).
- [Licencia del runtime](https://github.com/tree-sitter/tree-sitter/blob/master/LICENSE), [licencia del binding](https://github.com/tree-sitter/go-tree-sitter/blob/master/LICENSE) y licencias de las gramáticas [TypeScript](https://github.com/tree-sitter/tree-sitter-typescript/blob/master/LICENSE), [JavaScript](https://github.com/tree-sitter/tree-sitter-javascript/blob/master/LICENSE).
- [Compatibilidad ABI de Tree-sitter](https://tree-sitter.github.io/tree-sitter/using-parsers/7-abi-versions.html), [recuperación de errores sintácticos](https://tree-sitter.github.io/tree-sitter/using-parsers/queries/1-syntax.html), [CGO](https://pkg.go.dev/cmd/cgo) y [embed](https://pkg.go.dev/embed).

## 11. Estructura de directorios propuesta

```text
cmd/codeatlas/
internal/
  domain/
  scanner/
  analyzer/
    typescript/
    javascript/
  resolver/
  graph/
  snapshot/
  storage/
  diff/
  exporter/
  application/
  api/
  config/
  webassets/
    files/
      index.html
      css/
      js/
schemas/
  graph-v1.schema.json
  snapshot-v1.schema.json
  config-v1.schema.json
docs/
  adr/
  architecture.md
  data-model.md
  analyzers.md
fixtures/
  typescript/
  javascript/
AGENTS.md
go.mod
README.md
```

La estructura es un mapa de implementación futuro. Los recursos web se incrustarán mediante embed desde el paquete webassets, cuyo subdirectorio files contiene los archivos. Así se respeta el alcance de las rutas de embed. Las pruebas unitarias residirán junto a cada paquete; los fixtures serán pequeños, controlados y con resultados esperados. AGENTS.md y los esquemas disponibles se mantienen junto al código.

## 12. Plan por fases y condiciones de salida

| Fase | Entregables previstos | Condición de salida |
| --- | --- | --- |
| 0 · Diseño | Revisar propuesta, resolver decisiones pendientes, formalizar ADR, contratos, esquemas y estrategia de pruebas. | Aprobación explícita antes de programar. |
| 1 · Base y distribución | Tras aprobación, estructura Go, CLI mínima, prueba aislada de Tree-sitter y gramáticas, matriz de builds nativos. | Binarios arrancan sin compilador instalado en máquinas de prueba; ABI y licencias verificadas. |
| 2 · Descubrimiento | Inventario, exclusiones, lectura segura, hashes, configuración y diagnósticos. | Inventarios reproducibles; pruebas de solo lectura y rutas peligrosas superadas. |
| 3 · Extracción y resolución | Adaptadores TS/JS, índices de símbolos y reglas conservadoras de resolución. | Fixtures positivos, ambiguos y defectuosos producen relaciones y evidencias esperadas. |
| 4 · Grafo y almacenamiento | Validación, consultas, ciclos, impacto y snapshots atómicos. | Persistencia recuperable, invariantes y recorridos verificados. |
| 5 · Exploración | Servidor local, API, UI integrada, filtros, búsqueda e inspector. | Flujo completo operable sin Internet y pruebas de seguridad HTTP superadas. |
| 6 · Comparación y exportación | Diff y cuatro formatos, interfaz de comparación y CLI asociada. | Cambios esperados detectados y formatos validados. |
| 7 · Estabilización | Pruebas nativas, rendimiento, pruebas de interrupción, documentación y paquetes. | Matriz de distribución y criterios de aceptación aprobados. |

La caché incremental solo se incorpora si la medición justifica su coste y las pruebas demuestran invalidación correcta. No condiciona el primer funcionamiento del MVP.

## 13. Estrategia de pruebas y aceptación

| ID | Criterio verificable |
| --- | --- |
| AC-01 | Ejecutar análisis, exploración, comparación y exportación con red deshabilitada. |
| AC-02 | Comparar hashes y árbol de archivos antes y después; verificar que no se crearon archivos dentro de la raíz. |
| AC-03 | Detectar proyectos TS y JS en fixtures sin Git, incluidas rutas con espacios y Unicode. |
| AC-04 | Comparar grafos esperados para imports, exports, referencias de módulos, declaraciones y llamadas soportadas. |
| AC-05 | Sobrecargas, referencias dinámicas y configuración no soportada quedan probables o sin resolver con motivo. |
| AC-06 | Navegar, buscar, filtrar, expandir y consultar impacto sin cargar todo el grafo en pantalla. |
| AC-07 | Cada relación conserva ubicación válida, detector, regla y certeza; comprobar rangos con Unicode y CRLF. |
| AC-08 | Comparar altas, bajas y cambios de evidencia; avisar cambios de configuración y capturas parciales. |
| AC-09 | Validar JSON contra su esquema, GraphML como XML y su estructura, y DOT/Mermaid con fixtures y validadores en pruebas. |
| AC-10 | Ejecutar pruebas nativas en Windows, Linux y macOS sobre las arquitecturas publicadas. |
| AC-11 | Interrupciones de escritura no publican snapshots incompletos; el índice se reconstruye. |
| AC-12 | Rechazar escapes de ruta, orígenes HTTP no autorizados y destinos de escritura dentro del proyecto. |

Las pruebas de exportación que requieran herramientas externas se ejecutarán en el entorno de desarrollo, sin imponerlas al usuario final. Se usarán pruebas unitarias, fixtures de integración, pruebas de propiedad o fuzzing del lector de configuración y parsers de exportación, y pruebas de extremo a extremo sobre binarios distribuidos.

### Rendimiento

Metas del plan original para una máquina de referencia que deberá documentarse en fase 1.

- 5.000 archivos y aproximadamente 500.000 líneas en menos de 60 segundos.
- Memoria máxima del proceso inferior a 1 GB en ese escenario.
- Interfaz utilizable durante el análisis, con progreso y cancelación.
- Reanálisis con pocos cambios en menos de 10 segundos como objetivo condicionado a la caché y a su validación.

Registrar sistema, CPU, RAM, disco, conjunto de prueba, número de archivos y concurrencia. Medir tiempo total, memoria máxima y latencia de consultas. Las metas son objetivos de evaluación y todavía carecen de resultados medidos.

## 14. Riesgos y mitigaciones

| Riesgo | Mitigación |
| --- | --- |
| CGO dificulta compilación cruzada y distribución | Prueba temprana en runners nativos; publicar binarios por plataforma y auditar dependencias dinámicas. |
| Incompatibilidad ABI de gramáticas | Fijar versiones compatibles y probar carga y parsing en cada plataforma. |
| Falsos positivos por análisis sintáctico | Reglas conservadoras, evidencia, estados explícitos y fixtures negativos. |
| Configuraciones complejas o proyectos incompletos | Subconjuntos documentados, diagnósticos y snapshots parciales visibles. |
| Consumo de memoria en repositorios grandes | Limitar concurrencia y tamaño, liberar árboles nativos, paginar consultas y medir. |
| Inestabilidad de IDs ante movimientos | Documentar límites; mostrar altas y bajas y posponer detección de renombrados. |
| Exposición de información local vía HTTP o exportaciones | Loopback, validación de origen y host, token de sesión, escape y permisos locales. |
| Divergencia de rutas entre sistemas | Normalización controlada, pruebas de mayúsculas, Unicode, separadores y enlaces. |
| Dependencias o gramáticas nuevas | Inventario de licencias y versiones, revisión explícita de transitivas. |

## 15. Decisiones para aprobación

Se solicita aprobar el monolito modular en Go, el uso condicionado de CGO y gramáticas fijadas, el alcance de resolución conservadora, el almacenamiento externo y el contrato de evidencia. Se propone publicar Windows x64, Linux x64 y macOS arm64 y x64, sujeto a la prueba nativa de fase 1. La máquina de referencia de rendimiento se documentará en esa fase. Windows, Linux y macOS son obligatorios; la cobertura de CPU deberá publicarse expresamente.

El alcance excluye C# por decisión del responsable. La ejecución se organiza mediante las tareas del backlog.

## Estado de implementación

La cobertura y las limitaciones actuales del análisis se describen en [Análisis estático TS/JS](02-analisis/analisis-tsjs.md). CA-04 incorpora consultas, ciclos y persistencia. Consulta [Grafo y snapshots](03-grafo/grafo-y-snapshots.md).

CA-05 incorpora el [explorador local](05-interfaz/api-y-explorador.md). CA-06 incorpora [comparación y exportaciones](06-intercambio/comparacion-y-exportacion.md).
