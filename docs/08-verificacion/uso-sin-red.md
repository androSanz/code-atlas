# Operación offline

Los recursos de ambas interfaces se incorporan con go:embed. El runtime sirve HTTP en loopback y carece de CDN, telemetría y servicios remotos. La política de contenido restringe scripts, conexiones y recursos a la misma procedencia.

La compilación de Go requiere CGO y módulos disponibles. Node y npm solo son necesarios para reconstruir el frontend. En Linux se verificó npm ci --offline con la caché preparada y las pruebas Go con GOPROXY=off y GOTOOLCHAIN=local. Firefox verificó navegación local y recursos de la misma procedencia. La comparación no registró infracciones CSP.

El entorno rechazó unshare --net con Operation not permitted. La prueba con aislamiento completo de red permanece pendiente en un runner con permisos. La descarga inicial de dependencias de desarrollo requiere acceso al registro configurado.
