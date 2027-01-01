# Seguridad

El proyecto objetivo es entrada no confiable. El scanner confina lecturas, limita tamaños y omite enlaces observados. No ejecuta comandos del proyecto. Las salidas de almacenamiento deben quedar fuera de su raíz.

El servidor escucha en loopback y valida Host, Origin y token para operaciones mutables. Los datos se muestran como texto. Los procesos locales con acceso al puerto pueden consultar datos. Los snapshots y las anotaciones pueden revelar nombres y rutas sensibles.

No se ofrecen servicios remotos ni autenticación entre usuarios locales.

La interfaz moderna carga recursos embebidos y aplica la misma política de Host, Origin y token. Los documentos laterales tienen un máximo de 8 MiB y límites de grupos y pertenencias. Se validan identidad, referencias y ciclos antes de aplicar una revisión de sesión. La importación y reconciliación requieren una acción explícita del usuario.
