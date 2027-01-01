# Dependencias

go.mod y go.sum fijan go-tree-sitter, las gramáticas TypeScript y JavaScript y sus dependencias. Los avisos se conservan en third_party/licenses. CGO requiere un compilador C durante la construcción.

El frontend fija versiones en frontend/package.json y frontend/package-lock.json. Svelte y Cytoscape son las opciones de producción. Vue y G6 se incluyen en los recursos del prototipo. Vite, sus plugins, TypeScript y svelte-check se usan durante desarrollo. Los motivos constan en los ADR 002 y 005.

El inventario completo está en frontend/THIRD_PARTY.md. Los avisos disponibles en los paquetes runtime se sirven desde /modern/licenses.txt. Algunos paquetes declaran licencia en sus metadatos y no incluyen un archivo de licencia en la instalación npm; se enumeran al final del aviso. La licencia propia de CodeAtlas sigue pendiente de decisión.
