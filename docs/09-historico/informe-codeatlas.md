# Informe de CodeAtlas

## 1. ¿Qué hace?

CodeAtlas es una herramienta local que analiza proyectos TypeScript y JavaScript para mostrar su organización y las relaciones entre sus componentes. Permite explorar dependencias, consultar posibles impactos de cambios y comparar estados del proyecto.

El análisis es estático. Lee los archivos sin ejecutar el código del proyecto ni modificar sus fuentes o configuraciones.

## 2. Funcionalidades actuales

| Funcionalidad | Estado |
| --- | --- |
| Detectar archivos TypeScript y JavaScript | Disponible |
| Identificar clases, interfaces, funciones y métodos | Disponible |
| Detectar imports, exports y dependencias | Disponible |
| Identificar llamadas estáticamente resolubles | Disponible |
| Generar grafos de relaciones | Disponible |
| Visualizar diagramas interactivos | Disponible |
| Buscar y filtrar símbolos | Disponible |
| Consultar evidencia y ubicación de relaciones | Disponible |
| Consultar impacto de dependencias | Disponible |
| Detectar ciclos de dependencias | Disponible |
| Guardar y comparar capturas | Disponible |
| Exportar JSON, GraphML, DOT y Mermaid | Disponible |
| Ejecutar sin conexión | Disponible |
| Analizar C# | Fuera del alcance |

## 3. Flujo de análisis

```text
Proyecto TS/JS
      ↓
Descubrimiento de archivos
      ↓
Análisis sintáctico con Tree-sitter
      ↓
Resolución de símbolos y dependencias
      ↓
Construcción del grafo
      ↓
Explorador visual / Capturas / Exportación
```

El descubridor inventaría archivos y metadatos de proyecto. El análisis extrae declaraciones y referencias. La resolución vincula los destinos identificables y conserva la evidencia de cada relación.

## 4. Explorador visual

La interfaz web local permite navegar por proyectos, archivos y símbolos, visualizar clases e interfaces con sus miembros cargados y expandir relaciones progresivamente. Incluye zoom, desplazamiento, búsqueda, filtros e inspección de relaciones entrantes y salientes. También permite comparar capturas y consultar ciclos e impacto.

## 5. Certeza de las relaciones

| Estado | Significado |
| --- | --- |
| Confirmada (`confirmed`) | Existe evidencia suficiente dentro de las reglas soportadas. |
| Probable (`probable`) | Una regla permite inferir la relación con incertidumbre. |
| Sin resolver (`unresolved`) | Se observó una referencia cuyo destino no pudo determinarse. |

La evidencia conserva el archivo, el rango de origen, el detector y el motivo de la relación. Las consultas de impacto muestran caminos de dependencia estáticos y no garantizan efectos durante la ejecución.

## 6. Ejemplo de uso

```text
UserController
      ↓
UserService
      ↓
UserRepository
```

Si se modifica `UserRepository`, una consulta de relaciones entrantes permite identificar a `UserService` y, si las relaciones se resuelven, a `UserController`. Una captura anterior y otra posterior permiten revisar nodos, relaciones y evidencias añadidos, eliminados o modificados.

## 7. Arquitectura

CodeAtlas está desarrollado en Go como un monolito modular. El dominio y el grafo son independientes de la interfaz y de Tree-sitter.

| Módulo | Responsabilidad |
| --- | --- |
| `scanner` | Descubrimiento y lectura segura de archivos |
| `syntax` | Integración con Tree-sitter |
| `analyzer` | Extracción y resolución de símbolos |
| `domain` | Modelo de nodos, relaciones y evidencia |
| `graph` | Consultas, recorridos y ciclos |
| `storage` | Persistencia de capturas |
| `diff` | Comparación de capturas |
| `exporter` | Exportación del grafo |
| `api` | API HTTP local |
| `webassets` | Interfaz visual integrada |
| `cmd/codeatlas` | Interfaz de línea de comandos |

## 8. Seguridad y privacidad

- El código del proyecto analizado no se ejecuta.
- Las lecturas se confinan a la raíz seleccionada y los enlaces observados se omiten.
- Las capturas se almacenan fuera del proyecto analizado.
- El servidor escucha en `127.0.0.1` y valida origen, host y token para operaciones sensibles.
- La ejecución no requiere servicios remotos.

Las capturas y exportaciones pueden contener nombres y rutas sensibles. El servidor local confía en los procesos locales que pueden acceder a su puerto.

## 9. Estado del desarrollo

| Etapa | Estado |
| --- | --- |
| CA-01 · Base Go y distribución | Base implementada; validación nativa multiplataforma pendiente |
| CA-02 · Descubrimiento | Implementada |
| CA-03 · Análisis TS/JS | Implementada |
| CA-04 · Grafo y capturas | Implementada |
| CA-05 · API y explorador | Implementada |
| CA-06 · Comparación y exportaciones | Implementada |
| CA-07 · Estabilización y entrega | Pendiente |

## 10. Limitaciones

- No implementa completamente el sistema de tipos de TypeScript ni la resolución de módulos de Node.js.
- Algunas llamadas dinámicas, referencias ambiguas y configuraciones complejas quedan sin resolver.
- C# está fuera del alcance del MVP.
- No detecta renombrados entre capturas.
- La validación nativa completa para Windows, Linux y macOS sigue pendiente.
- Los objetivos de rendimiento sobre repositorios grandes requieren mediciones documentadas.

## 11. Cómo utilizarlo

Desde la raíz del repositorio, con Go 1.25 o posterior y un compilador C compatible con CGO:

```sh
go run ./cmd/codeatlas serve
go run ./cmd/codeatlas scan ./mi-proyecto
go run ./cmd/codeatlas analyze ./mi-proyecto
go run ./cmd/codeatlas snapshot save ./mi-proyecto
go run ./cmd/codeatlas snapshot list
```

`serve` imprime una URL local para abrir el explorador. Al usarlo, introduce la ruta absoluta del proyecto en la interfaz.

Para comparar o exportar, sustituye los identificadores por los devueltos al guardar las capturas:

```sh
go run ./cmd/codeatlas diff ID_ANTERIOR ID_POSTERIOR
go run ./cmd/codeatlas export --format dot ID
```

## 12. Verificación y referencias

Las pruebas Go y las pruebas locales de geometría del diagrama pasaron en Linux durante la preparación del informe. Esto no verifica la distribución en otros sistemas operativos.

- [Arquitectura del MVP](../propuesta-arquitectura-mvp.md)
- [Backlog](../backlog-mvp.md)
- [Análisis TS/JS](../02-analisis/analisis-tsjs.md)
- [Grafo y capturas](../03-grafo/grafo-y-snapshots.md)
- [API y explorador](../05-interfaz/api-y-explorador.md)
- [Comparación y exportación](../06-intercambio/comparacion-y-exportacion.md)
