# Interfaz local

Consultar [arquitectura y plan de evolución](arquitectura-ui.md) para los componentes compartidos y las siguientes etapas.

La aplicación moderna se abre en /. /modern/ sigue disponible para enlaces existentes. Svelte 5 y TypeScript gestionan estados y navegación. Cytoscape renderiza el overview a través de frontend/src/graph. El adaptador también implementa G6 para la comparación. Vue 3 se usa en /modern/prototype.html.

La aplicación ofrece profundidad estructural, navegación por grupos, paginación, evidencia de dependencias, búsqueda, impacto, flujos candidatos y edición de revisiones. Las listas y controles permiten seleccionar elementos con teclado. Los datos no se insertan como HTML.

## Construcción

Con Node 24 o posterior y las dependencias de desarrollo disponibles

    cd frontend
    npm ci --ignore-scripts --no-audit --no-fund
    npm run check
    npm test
    npm run build

Vite escribe recursos en internal/webassets/files/modern. Go los incorpora mediante go:embed. Los artefactos generados se conservan en el repositorio para compilar Go sin Node. Después de modificar el frontend se debe reconstruir y revisar esos recursos.

Las dependencias y sus avisos se inventarían en frontend/THIRD_PARTY.md y /modern/licenses.txt. npm run licenses regenera el inventario a partir del lockfile y de las licencias incluidas en los paquetes instalados.

## Comparación

La página de prototipos admite size=6, 100 o 500 y parámetros framework=Vue y engine=g6. El test Firefox admite COMPARE=1 para tiempos y MEMORY=1 para PSS muestreado en Linux. Se necesita un servidor local con una captura para el smoke funcional. Véase [pruebas](../08-verificacion/pruebas.md).

La comparación y la exportación de capturas se encuentran en la pestaña Comparar y exportar del explorador. El explorador clásico se retiró.
