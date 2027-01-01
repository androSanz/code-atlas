# Accesibilidad de la interfaz

## Comprobaciones automatizadas

El proyecto ejecuta las comprobaciones de Svelte y TypeScript con
`npm run check` en `frontend`. Las pruebas unitarias cubren las validaciones
compartidas. La prueba local de Firefox comprueba las etiquetas de controles
de la vista inicial, el enlace para saltar al contenido, la navegación por
teclado, las regiones de estado y alerta y los recorridos principales.

El grafo dispone de listas y controles HTML para consultar grupos y
dependencias mediante teclado. Los paneles plegables usan elementos
`details` y `summary`. Los campos comparten etiquetas y mensajes asociados.
La interfaz respeta la preferencia de movimiento reducido.

## Revisión manual según WCAG 2.2 AA

La cobertura automática es parcial. Antes de declarar conformidad se debe
revisar cada vista con teclado y lector de pantalla, comprobar el orden y la
visibilidad del foco, la ausencia de trampas y los anuncios de cambios.
Verificar contraste de texto y controles en todos sus estados, ampliación al
200 %, redistribución a 320 píxeles CSS y tamaño de objetivos. Revisar también
errores de formularios, contenido plegable y alternativas al grafo con
capturas grandes. Registrar navegador, tecnología de asistencia y resultados
de cada revisión.
