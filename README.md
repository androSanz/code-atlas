# CodeAtlas

Herramienta local para analizar y explorar dependencias estructurales de TypeScript y JavaScript. El MVP usa Go y Tree-sitter. C# queda fuera del alcance inicial.

## Estado

En desarrollo. La CLI, el análisis TS/JS, los snapshots y el explorador local están disponibles. La comparación y las exportaciones están disponibles.

## Requisitos de desarrollo

- Go 1.25 o posterior.
- Compilador C compatible con CGO, como GCC o Clang. En Windows se necesita una instalación compatible de GCC/MinGW-w64.
- Acceso inicial a los módulos Go o una caché local preparada. Los binarios no necesitan Internet ni un compilador C para ejecutarse.

## Verificación local

```sh
go test ./...
go build -o bin/codeatlas ./cmd/codeatlas
./bin/codeatlas doctor
```

En Windows, usa `go build -o bin/codeatlas.exe ./cmd/codeatlas` y `./bin/codeatlas.exe doctor`. El comando `doctor` comprueba las gramáticas con ejemplos incorporados. No lee ni ejecuta proyectos.

La matriz de CI propuesta cubre Linux x64, Windows x64 y macOS arm64/x64. Las pruebas nativas de cada plataforma se ejecutarán cuando se configure un servicio de CI compatible.

## Documentación

Consulta el [índice por etapas de implementación](docs/README.md).

## Diseño y tareas

- [Arquitectura del MVP](docs/propuesta-arquitectura-mvp.md)
- [Backlog y criterios de cierre](docs/backlog-mvp.md)

## Dependencias

Tree-sitter y sus gramáticas TypeScript y JavaScript se fijan en `go.mod` y `go.sum`. Se requiere CGO para la integración nativa. La aplicación prevista funcionará sin acceso a la red durante su ejecución. Las descargas de módulos pertenecen al entorno de construcción.

Las licencias de los componentes incorporados se conservan en [third_party/licenses](third_party/licenses).

El explorador moderno se abre en la raíz / del servidor local. La ruta /modern/ se conserva para enlaces existentes. Los recursos están embebidos en Go. Para reconstruirlos, consultar [la guía frontend](docs/05-interfaz/frontend.md). El inventario de dependencias está en [frontend/THIRD_PARTY.md](frontend/THIRD_PARTY.md).

## Flujo de desarrollo

Cada tarea se inicia en una rama `task/...` creada desde `stage`. Al finalizar se ejecutan las pruebas, se crea un commit y, si pasan, se integra la rama en `stage` mediante merge local. El flujo detallado está en `AGENTS.md`.

## Inventario local

```sh
go run ./cmd/codeatlas scan ./mi-proyecto
go run ./cmd/codeatlas scan --exclude generated --max-files 5000 ./mi-proyecto
go run ./cmd/codeatlas scan --config ./opciones.json ./mi-proyecto
```

Las opciones preceden al directorio. La salida estándar contiene un inventario JSON con rutas relativas, hashes SHA-256, marcadores de proyecto y diagnósticos. Si se redirige la salida a un archivo, elige una ubicación fuera del proyecto analizado.

La configuración opcional es un objeto JSON según [config-v1.schema.json](schemas/config-v1.schema.json). Por ejemplo, `{"excludeDirs":["generated"],"maxFiles":5000,"maxFileBytes":8388608}`. Los límites de la CLI prevalecen sobre los del archivo y las exclusiones se suman a las predeterminadas.

Códigos de salida de scan: 0 para inventario completo, 1 para error de lectura, cancelación o salida, 2 para argumentos o configuración inválidos y 3 para inventario parcial con diagnósticos.

Se reconocen .ts, .tsx, .mts, .cts, .js, .jsx, .mjs y .cjs, además de package.json y tsconfig*.json. Los archivos de configuración se interpretan como datos. Se admiten comentarios y comas finales en tsconfig. No se evalúan extends ni scripts. Los enlaces simbólicos observados se omiten y se notifican. Se excluyen por defecto directorios como node_modules, dist, build, bin y obj.

La lectura usa os.Root para confinar accesos a la raíz seleccionada. Se comprueban componentes y cambios de archivo durante la lectura. Un árbol que cambia concurrentemente puede generar un inventario parcial. El inventario aún no incluye relaciones ni snapshots.

## Análisis estructural

```sh
go run ./cmd/codeatlas analyze ./fixtures/tsjs
```

La orden produce nodos y relaciones con evidencia y certeza. Consulta la [cobertura y las limitaciones](docs/02-analisis/analisis-tsjs.md).

## Snapshots y consultas

```sh
go run ./cmd/codeatlas snapshot save ./fixtures/tsjs
go run ./cmd/codeatlas snapshot list
```

Usa el ID devuelto con `search`, `query`, `inspect` y `cycles`. Consulta la [guía de grafo y snapshots](docs/03-grafo/grafo-y-snapshots.md) para opciones y ubicación del almacén.

## Explorador web local

```sh
go run ./cmd/codeatlas serve
```

Abre la URL de loopback que imprime el comando. Permite analizar una ruta absoluta, explorar capturas e inspeccionar evidencias sin conexión. Consulta la [guía de API y explorador](docs/05-interfaz/api-y-explorador.md).

## Comparación y exportaciones

```sh
go run ./cmd/codeatlas diff ID_ANTERIOR ID_POSTERIOR
go run ./cmd/codeatlas export --format dot ID
```

Consulta la [guía de comparación y exportación](docs/06-intercambio/comparacion-y-exportacion.md) para formatos, opciones y seguridad de escritura.
