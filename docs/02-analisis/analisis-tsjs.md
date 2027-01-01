# Análisis estático TS/JS

`codeatlas analyze <directorio>` produce un grafo JSON según [graph-v1.schema.json](../../schemas/graph-v1.schema.json). Acepta las opciones de `scan`. El inventario se verifica con hashes antes de leer cada archivo para el análisis. Un archivo modificado entre ambas lecturas produce un diagnóstico y un resultado parcial.

## Cobertura

- Módulos, archivos, proyectos delimitados por package.json o tsconfig.json, clases, interfaces, tipos, enums, funciones, métodos, propiedades y variables simples.
- Imports y exports ESM, reexportaciones simples y con asterisco, `require` literal y patrones CommonJS de asignación de identificadores, objetos simples y funciones.
- Referencias a tipos e identificadores en expresiones seleccionadas, llamadas a funciones y constructores estáticamente identificables.
- Referencias de proyecto declaradas en tsconfig.json y dependencias declaradas en package.json. La pertenencia de archivos al proyecto se infiere por el directorio más cercano.
- Rutas relativas e index, sustitución de extensiones JS por TS y alias simples con un asterisco en baseUrl/paths. Las rutas con varios candidatos quedan sin resolver.

## Certeza y límites

Cada relación incluye evidencia con archivo, intervalo de bytes semiabierto, líneas y columnas desde 1 medidas en bytes UTF-8. Las relaciones sobre configuración pueden señalar el archivo completo. `confirmed` indica una declaración o destino estático único dentro de las reglas soportadas. `probable` identifica inferencias, como la pertenencia por directorio o una llamada a un método mediante `this`. `unresolved` conserva el identificador observado sin inventar un destino.

El análisis no implementa el sistema de tipos de TypeScript, la resolución completa de Node.js, la evaluación de paquetes ni la ejecución de módulos. Las llamadas dinámicas, propiedades de receptores desconocidos, sobrecargas ambiguas, bindings reasignados y referencias externas sin destino verificable pueden quedar sin resolver. No se evalúan `extends` de tsconfig ni reglas avanzadas de package exports. La herencia de configuración y los errores sintácticos generan diagnósticos de cobertura parcial. Los archivos con errores sintácticos degradan las relaciones confirmadas a probables.

Las identidades se derivan del tipo, ruta y nombre cualificado. Los símbolos duplicados se distinguen mediante un ordinal según el orden de declaración. Mover o renombrar archivos cambia sus identificadores.

## Prueba local

```sh
go run ./cmd/codeatlas analyze ./fixtures/tsjs
```

El código de salida es 0 para un grafo completo según las reglas soportadas, 3 para un resultado parcial y 1 para un error. Una referencia sin resolver por sí sola no convierte el resultado en parcial. Para capturas y consultas, ver [Grafo y snapshots](../03-grafo/grafo-y-snapshots.md).
