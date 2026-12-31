# CodeAtlas

Herramienta local para analizar y explorar dependencias estructurales de TypeScript y JavaScript. El MVP usa Go y Tree-sitter. C# queda fuera del alcance inicial.

## Estado

En desarrollo. La base incluye la CLI y la integración nativa de las gramáticas. El análisis de proyectos, los snapshots y la interfaz web todavía están pendientes.

## Requisitos de desarrollo

- Go 1.23 o posterior.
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

## Diseño y tareas

- [Arquitectura del MVP](docs/propuesta-arquitectura-mvp.md)
- [Backlog y criterios de cierre](docs/backlog-mvp.md)

## Dependencias

Tree-sitter y sus gramáticas TypeScript y JavaScript se fijan en `go.mod` y `go.sum`. Se requiere CGO para la integración nativa. La aplicación prevista funcionará sin acceso a la red durante su ejecución. Las descargas de módulos pertenecen al entorno de construcción.

Las licencias de los componentes incorporados se conservan en [third_party/licenses](third_party/licenses/).

## Flujo de desarrollo

Cada tarea se inicia en una rama `task/...` creada desde `stage`. Al finalizar se ejecutan las pruebas, se crea un commit y, si pasan, se integra la rama en `stage` mediante merge local. El flujo detallado está en `AGENTS.md`.
