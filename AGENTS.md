# CodeAtlas

- Consultar docs/propuesta-arquitectura-mvp.md y docs/backlog-mvp.md antes de trabajar.
- El MVP cubre TypeScript y JavaScript. C# queda fuera del alcance.
- Mantener el núcleo independiente de la interfaz y de Tree-sitter.
- No ejecutar código ni herramientas del proyecto analizado, ni modificar sus archivos.
- Toda relación debe conservar evidencia, ubicación y certeza. Señalar las inferencias y referencias sin resolver.
- No añadir servicios remotos, telemetría o recursos web externos durante la ejecución.
- Justificar y documentar nuevas dependencias antes de incorporarlas.
- Actualizar pruebas, esquemas y documentación cuando cambie el modelo.
- Ejecutar go test ./... y las comprobaciones pertinentes antes de cerrar una tarea.

## Flujo Git

- Antes de iniciar cada tarea, crear una rama propia desde `stage`, con un nombre como `task/ca-02-discovery`.
- Trabajar y registrar los cambios en la rama de la tarea. Nunca editar ni crear commits de trabajo directamente en `stage`.
- Al terminar, ejecutar `go test ./...` y las verificaciones pertinentes. Corregir los fallos antes de integrar.
- Crear un commit con los cambios de la tarea. Si las pruebas pasan, integrar la rama en `stage` mediante merge local.
- Si las pruebas o el merge fallan, resolver el problema y volver a verificar antes de dar la tarea por cerrada.
- No publicar ramas ni modificar `main` sin autorización explícita.
