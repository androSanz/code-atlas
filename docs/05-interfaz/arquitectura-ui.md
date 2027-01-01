# Arquitectura y evolución de la interfaz

## Estado actual

La aplicación Svelte y TypeScript consume la API local de CodeAtlas. El dominio, las reglas de análisis y la persistencia permanecen en Go. Cytoscape se integra mediante el adaptador de `frontend/src/graph`. Los recursos compilados se incorporan al binario.

`App.svelte` coordina la captura activa, la navegación, las solicitudes y el detalle seleccionado. Las vistas de arquitectura, investigación y flujos reciben datos y callbacks. Revisiones y comparación conservan su estado de edición local.

## Componentes compartidos

Los componentes de `frontend/src/ui` concentran patrones de presentación.

| Componente | Responsabilidad |
| --- | --- |
| Button | Botón HTML con variantes primaria, secundaria y de peligro. Los formularios indican `type="submit"`. |
| Panel | Región de contenido o detalle con estado de carga accesible. |
| ViewNav | Navegación por vistas con indicador de página activa. |
| Notice | Mensajes informativos, de éxito y error anunciados por tecnologías de asistencia. |
| EmptyState | Explicación de estados vacíos y orientación para continuar. |

Los estilos globales de `frontend/src/style.css` definen colores, espaciado, foco visible y adaptación a pantallas estrechas. Usar controles HTML nativos con etiquetas asociadas. Las listas ofrecen acceso por teclado a elementos del grafo. Los mensajes de error usan alertas y las actualizaciones ordinarias usan regiones de estado. El enlace para saltar al contenido permite omitir la cabecera. Se respeta la preferencia de movimiento reducido.

## Plan de evolución

1. **Base compartida, aplicada.** Unificar controles, navegación y feedback. Separar vistas de arquitectura, investigación y flujos. Mantener los contratos actuales y verificar navegación, estados vacíos y operaciones con Firefox.
2. **Estado por función.** Extraer la coordinación de consultas y cancelación en módulos TypeScript por vista. Definir estados de carga, error, vacío, éxito y resultados parciales. Mantener la captura activa y la selección compartida en el nivel superior.
3. **Inspector y formularios.** Separar el inspector de evidencia y crear controles de campo con ayuda y errores asociados. Presentar evidencia estructurada, conservando acceso al JSON. Incorporar confirmación para operaciones destructivas de borrador cuando corresponda.
4. **Accesibilidad y consistencia.** Añadir pruebas de teclado, anuncios de cambios y foco después de navegar. Revisar contraste, zoom, lectores de pantalla y tamaño de controles. Objetivo WCAG 2.2 AA sujeto a auditoría.
5. **Escala y entrega.** Medir latencia y memoria con capturas grandes. Evaluar carga diferida y virtualización accesible según mediciones. Ejecutar pruebas frontend y smoke de navegador en CI y validar recursos embebidos reproducibles.

## Reglas para nuevas vistas

- Consumir contratos de `api.ts` y mantener las llamadas HTTP fuera de componentes visuales compartidos.
- Usar componentes de `ui` para patrones existentes. Agregar variantes cuando exista un uso concreto.
- Mantener el estado de edición local a la vista y elevar al coordinador la captura y el detalle compartidos.
- Conservar evidencia, certeza y advertencias de truncamiento. Ofrecer una alternativa textual a la interacción gráfica.
- Incluir feedback para operaciones asíncronas y comprobar el flujo completo con teclado.
- Reconstruir con `npm run build` y ejecutar las verificaciones de [pruebas](../08-verificacion/pruebas.md).

## Explorador visual

SymbolExplorer mantiene el foco, la profundidad y el historial local. SymbolCard presenta tipo y ubicación observados. EvidenceView muestra la procedencia de cada relación. Fold carga el contenido al abrir el apartado y agrupa las dependencias. El límite de exploración protege la vista ante grafos grandes. Las descripciones de tarjetas proceden del tipo de nodo y no atribuyen responsabilidades de negocio.

## Estado y formularios

La navegación y paginación de arquitectura se mantienen en
`frontend/src/state/architecture.svelte.ts`. Las consultas de investigación y
flujos tienen estados independientes en `frontend/src/state/investigation.svelte.ts`.
La aplicación coordina la selección compartida y los cambios de captura.

Los campos de texto reutilizan `TextField` para asociar etiqueta, ayuda y error.
Las rutas de proyecto y las altas de grupos usan validaciones comunes en
`frontend/src/validation.ts`. El servidor conserva la validación definitiva.
