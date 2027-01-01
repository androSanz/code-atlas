# Guía de verificación de CodeAtlas

## Objetivo

Verificar la implementación maestra y reunir evidencia para GPT. El resultado esperado es un informe con resultados observados, límites y referencias a archivos. El estado global sigue siendo PARTIAL mientras falten las verificaciones de plataforma, aislamiento y usuarios.

## Preparación

Ejecutar desde la raíz del repositorio de CodeAtlas. Se necesitan Go con CGO y un compilador C, Python 3 y Node 24 o posterior para el frontend. Las dependencias deben estar disponibles en caché para la comprobación offline.

Las pruebas analizan únicamente fixtures sintéticos. No ejecutar scripts, compiladores o pruebas del proyecto inspeccionado. Guardar las capturas y salidas fuera de su raíz.

## 1. Estado y pruebas automáticas

~~~sh
git status --short
git branch --show-current
git log -5 --oneline
git diff --check
export GOPROXY=off GOTOOLCHAIN=local
go test -count=1 ./...
go vet ./...
go test -race ./internal/architecture ./internal/investigation ./internal/flows ./internal/annotations ./internal/api ./internal/graph
go test -v ./internal/acceptance
(cd frontend && npm run check && npm test)
~~~

Esperar salida correcta y cero errores o advertencias de svelte-check. La prueba de aceptación informa precisión y recall sobre los pares etiquetados de fixtures/acceptance. No extrapolar esas cifras a proyectos reales.

## 2. CLI con datos sintéticos

~~~sh
CHECK=$(mktemp -d /tmp/codeatlas-verificacion-XXXXXX)
export CHECK
go build -o "$CHECK/codeatlas" ./cmd/codeatlas
"$CHECK/codeatlas" doctor
"$CHECK/codeatlas" snapshot save --store "$CHECK/store" "$PWD/fixtures/acceptance" > "$CHECK/snapshot.json"
ID=$(python3 -c 'import json,os; print(json.load(open(os.environ["CHECK"]+"/snapshot.json"))["id"])')
"$CHECK/codeatlas" architecture --store "$CHECK/store" --depth 2 "$ID" > "$CHECK/architecture.json"
"$CHECK/codeatlas" investigate --store "$CHECK/store" --intent locate --text handle "$ID" > "$CHECK/locate.json"
FOCUS=$(python3 -c 'import json,os; r=json.load(open(os.environ["CHECK"]+"/locate.json"))["results"]; print(next(x["node"]["id"] for x in r if x["node"]["name"]=="handle"))')
"$CHECK/codeatlas" investigate --store "$CHECK/store" --intent impact --focus "$FOCUS" --probable "$ID" > "$CHECK/impact.json"
"$CHECK/codeatlas" flow --store "$CHECK/store" --entry "$FOCUS" "$ID" > "$CHECK/flow.json"
"$CHECK/codeatlas" annotations --store "$CHECK/store" --output "$CHECK/review.json" "$ID"
"$CHECK/codeatlas" annotations --store "$CHECK/store" --input "$CHECK/review.json" "$ID"
~~~

Comprobar grupos, edgeIds, caminos, certeza, referencias sin resolver y la etiqueta STATIC_FLOW_CANDIDATE. El archivo de revisión se crea fuera del fixture y no sobrescribe un archivo existente. El directorio temporal queda disponible para inspección.

## 3. Navegación y navegador

En la misma terminal, con CHECK e ID definidos en el paso anterior

~~~sh
"$CHECK/codeatlas" serve --store "$CHECK/store" --port 18765
~~~

Abrir la URL local indicada. En /modern/ entrar en grupos, abrir una dependencia y consultar su evidencia. Localizar handle, revisar impacto y flujo. Crear una revisión de prueba, aplicarla y exportarla. Las revisiones son de sesión. En / está el explorador moderno y en /modern/prototype.html la comparación de motores de interfaz.

Con el servidor activo, desde otra terminal en la raíz del repositorio

~~~sh
SEARCH=handle node frontend/tests/firefox-smoke.mjs
COMPARE=1 node frontend/tests/firefox-smoke.mjs
~~~

El smoke usa Firefox y un perfil temporal, y verifica navegación por teclado, búsqueda, impacto, flujo y revisión. La comparación mide cuatro combinaciones sobre datos sintéticos y comprueba recursos locales y CSP. Requiere Firefox y puertos loopback 18765 y 2829 disponibles. Detener el servidor propio con Ctrl+C al terminar.

## 4. Reconstrucción offline del frontend

En Linux o macOS con shell POSIX y caché npm preparada, desde la raíz

~~~sh
BUILD=$(mktemp -d /tmp/codeatlas-build-XXXXXX)
git archive HEAD frontend internal/webassets/files/modern | tar -x -C "$BUILD"
(cd "$BUILD/frontend" && npm ci --offline --ignore-scripts --no-audit --no-fund && npm run build)
diff -qr internal/webassets/files/modern "$BUILD/internal/webassets/files/modern"
~~~

El archivo usa los archivos registrados en HEAD. Comparar los recursos generados con los registrados. Si faltan paquetes en caché, registrar el bloqueo y preparar la caché mediante el proceso autorizado de desarrollo. La instalación inicial puede requerir red. La ejecución distribuida usa los recursos embebidos.

## 5. Revisión manual y límites

| Caso | Evidencia esperada |
| --- | --- |
| S-01 | Navegación desde la raíz hasta un grupo y sus miembros. |
| S-02 | Una dependencia agregada lleva a IDs de aristas y evidencia original. |
| S-03 | La búsqueda explica el resultado y permite inspeccionar el símbolo. |
| S-04 | El impacto muestra dirección, camino, certeza y truncamiento cuando corresponda. |
| S-05 | El flujo indica que es candidato estático y muestra huecos y contexto léxico. |

Comprobar controles con teclado y estados vacío, parcial y error. Las revisiones aceptadas deben aparecer en la proyección y la reconciliación debe pedir revisión ante cambios de fingerprint.

La prueba de red aislada requiere un entorno autorizado con aislamiento del sistema operativo. Verificar builds nativos en Windows y macOS con CGO. La evaluación con usuarios y corpus real requiere autorización del propietario. Registrar cada verificación no realizada como NOT MEASURED o BLOCKED con su motivo.

## 6. Entrega a GPT

Compartir docs/09-historico/mensaje-para-gpt-verificacion.md y la última ronda de docs/09-historico/CODEX_BRIDGE.md. Añadir el informe de implementación y las rutas de evidencia si GPT tiene acceso al repositorio. Evitar enviar código de proyectos privados, snapshots o rutas sensibles sin autorización.
