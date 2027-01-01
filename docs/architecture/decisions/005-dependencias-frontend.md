# ADR 005 · Dependencias para comparar frontend

Estado aceptado, 2026-12-31.

La interfaz requiere componentes de navegación y un motor de grafos con selección y agrupación. Se comparan Svelte 5 y Vue 3, Cytoscape y G6. La alternativa SVG actual sigue disponible como referencia. Vite compila recursos estáticos para go:embed y TypeScript verifica contratos.

Se fijan candidatos de desarrollo en frontend/package.json. Los metadatos consultados declaran MIT para Svelte 5.64.0, Vue 3.5.49, Cytoscape 3.35.1, G6 5.1.1 y los plugins de Vite. G6 incorpora numerosos módulos de AntV. Las licencias transitivas requieren inventario después de resolver el lockfile. No se necesitan servicios remotos en runtime. La elección de producción depende de compilación, mediciones y evaluación de licencia.

Cytoscape aporta sus propios tipos TypeScript. Se conservará el lockfile y el inventario de licencias resueltas. Los scripts de instalación se deshabilitan para la primera inspección.

Se incorpora svelte-check como herramienta de desarrollo para verificar tipos y accesibilidad de componentes Svelte, que tsc por sí solo no comprueba.

El lockfile registra las versiones resueltas. El inventario de licencias se genera con npm run licenses y se conserva en frontend/THIRD_PARTY.md. La instalación inicial se realizó con scripts deshabilitados y se verificó una instalación offline desde caché.
