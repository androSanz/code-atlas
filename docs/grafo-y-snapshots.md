# Grafo y snapshots

## Capturas locales

```sh
go run ./cmd/codeatlas snapshot save --store /ruta/fuera/del/proyecto ./fixtures/tsjs
go run ./cmd/codeatlas snapshot list --store /ruta/fuera/del/proyecto
go run ./cmd/codeatlas snapshot show --store /ruta/fuera/del/proyecto ID
```

Sustituye `ID` por el identificador devuelto al guardar. Las opciones preceden a los argumentos. `snapshot save` acepta `--config` con el mismo archivo de opciones de `scan`. Se puede omitir `--store` para usar el directorio local de datos del usuario.

En Linux se usa XDG_DATA_HOME si es absoluto y, en su defecto, ~/.local/share. En Windows se usa LOCALAPPDATA si es absoluto. En macOS y como alternativa de plataforma se usa el directorio que devuelve os.UserConfigDir. Se añade codeatlas/snapshots a esa base. El almacén nunca debe quedar dentro de la raíz analizada.

Cada captura reserva un directorio de ID aleatorio. Escribe un archivo temporal comprimido, sincroniza el archivo y lo publica mediante rename dentro del directorio reservado. Una captura publicada no se sobrescribe. El listado reconstruye el índice desde los archivos publicados y reporta entradas incompletas o dañadas en `issues`. Una interrupción puede dejar un directorio sin publicar. Su eliminación es manual. La sincronización de directorios es de mejor esfuerzo según el sistema de archivos.

El archivo contiene un sobre JSON con SHA-256 del snapshot y se comprime con GZIP. Al cargar se validan checksum, versión, grafo, inventario y límites de evidencia. El checksum detecta corrupción accidental y carece de autenticación criptográfica. El tamaño descomprimido máximo del snapshot es 512 MiB.

La captura registra ruta local, identidad de raíz, fecha UTC, versiones de analizador y gramáticas, opciones efectivas, hashes de configuración e inventario, archivos y grafo. Puede contener nombres y rutas sensibles. No guarda copias de código. Una captura parcial se conserva con sus diagnósticos y el comando devuelve 3.

## Consultas

```sh
go run ./cmd/codeatlas search --store /ruta/almacen ID "GreetingService"
go run ./cmd/codeatlas query --store /ruta/almacen --direction in --depth 3 ID NODE_ID
go run ./cmd/codeatlas inspect --store /ruta/almacen ID EDGE_OR_NODE_ID
go run ./cmd/codeatlas cycles --store /ruta/almacen ID
```

`query` incluye el nodo inicial y sigue relaciones entrantes por defecto. `--direction` acepta in, out y both. `--depth` admite 0..100 y `--limit` 1..10000. La confianza de cada recorrido refleja la relación más débil del camino elegido. `truncated` indica que se alcanzó el límite de nodos.

Las consultas y ciclos usan relaciones de dependencia confirmadas por defecto. `--probable` incluye inferencias. `--kind` permite elegir tipos explícitos y se puede repetir, por ejemplo `--kind CALLS`. La contención queda fuera de los recorridos por defecto. Los ciclos son componentes fuertemente conexas, incluyendo autoaristas.

`search` acepta `--limit` de 1..500 y `--offset` desde 0. `nextOffset` vale -1 cuando no hay más resultados. `inspect` devuelve el nodo o la relación completa, incluidas sus evidencias.

## Decisiones

Se requiere Go 1.25 para publicar archivos mediante os.Root.Rename y confinar las operaciones de escritura al almacén abierto. El índice de grafo mantiene copias de nodos y evidencias. Los algoritmos de ciclos y recorridos son iterativos. Las capturas se cargan completas en memoria y el listado valida cada archivo publicado. Para historiales grandes se evaluará un índice persistente a partir de mediciones.
