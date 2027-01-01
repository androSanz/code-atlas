# Pruebas

    go test -count=1 ./...
    go vet ./...
    go test -race ./internal/architecture ./internal/investigation ./internal/flows ./internal/annotations ./internal/api
    node --test internal/webassets/diagram_test.cjs
    cd frontend
    npm run check
    npm test
    npm run build

Las pruebas analizan fixtures sintéticos como texto. No ejecutan código ni herramientas de los proyectos analizados.

## Firefox

Iniciar CodeAtlas con una captura sintética de fixtures/acceptance. Con el servidor en 127.0.0.1:18765

    SEARCH=handle node frontend/tests/firefox-smoke.mjs
    COMPARE=1 node frontend/tests/firefox-smoke.mjs
    MEMORY=1 FRAMEWORK=Svelte ENGINE=cytoscape node frontend/tests/firefox-smoke.mjs

El smoke usa Marionette y un perfil temporal. MEMORY requiere Linux con /proc y mide PSS muestreado del árbol de procesos Firefox. La comparación ejecuta cinco montajes por combinación. El test funcional verifica teclado, búsqueda, impacto, flujo y revisión de sesión.

## Corpus de aceptación

internal/acceptance analiza fixtures/acceptance y compara llamadas con reference.json. La referencia cubre seis pares de llamadas en seis funciones seleccionadas. El resultado observado fue precisión 6/6 y recall 6/6, con cuatro llamadas sin resolver. La medición es sintética y no estima precisión sobre proyectos reales. El test comprueba evidencia agregada, búsqueda, impacto por símbolo y grupo y ramas candidatas.
