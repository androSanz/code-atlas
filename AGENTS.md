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
