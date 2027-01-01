# Seguridad

El proyecto objetivo es entrada no confiable. El scanner confina lecturas, limita tamaños y omite enlaces observados. No ejecuta comandos del proyecto. Las salidas de almacenamiento deben quedar fuera de su raíz.

El servidor escucha en loopback y valida Host, Origin y token para operaciones mutables. Los datos se muestran como texto. Los procesos locales con acceso al puerto pueden consultar datos. Los snapshots y las anotaciones pueden revelar nombres y rutas sensibles.

No se ofrecen servicios remotos ni autenticación entre usuarios locales.

La interfaz carga recursos embebidos y aplica la misma política de Host, Origin y token. Los documentos laterales tienen un máximo de 8 MiB y límites de grupos y pertenencias. Se validan identidad, referencias y ciclos antes de aplicar una revisión de sesión. La importación y reconciliación requieren una acción explícita del usuario.

## Operación sin red

Los recursos de la interfaz se incorporan con go:embed. El servidor no utiliza CDN, telemetría ni servicios remotos. La política CSP restringe los recursos a la misma procedencia. Go requiere CGO y módulos disponibles para compilar. Node y npm se necesitan para reconstruir el frontend. La instalación inicial de dependencias de desarrollo puede requerir acceso al registro.

La prueba con aislamiento completo de red requiere un entorno autorizado. Las pruebas offline se pueden ejecutar con las dependencias preparadas en caché.
