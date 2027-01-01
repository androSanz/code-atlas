# Guía de usuario

Iniciar el servidor local con go run ./cmd/codeatlas serve y abrir la URL indicada. La URL abre el explorador moderno. La pestaña Comparar y exportar permite consultar diferencias y descargar el grafo de una captura.

En el explorador moderno se puede analizar una ruta absoluta o seleccionar una captura. Elegir la profundidad estructural y entrar en un grupo para explorar sus miembros. Seleccionar una dependencia permite consultar las relaciones originales y sus evidencias.

Investigación e impacto permite localizar un símbolo por nombre o ruta y consultar sus dependencias potenciales. Ajustar profundidad, dirección y la inclusión de relaciones probables. Flujos candidatos presenta llamadas estáticas y huecos disponibles. Los resultados pueden estar truncados.

Para crear una revisión, seleccionar primero un símbolo, abrir Revisiones y crear un grupo. Añadir el símbolo, indicar el motivo y elegir el estado de revisión. Aplicar el borrador y exportar el JSON para conservarlo. Importar un documento anterior permite proponer una reconciliación. Las revisiones aplicadas duran la sesión del servidor.

La CLI ofrece architecture, investigate, flow y annotations. La guía de API contiene ejemplos. Las consultas locales no requieren cuentas.

## Explorar símbolos

Selecciona un símbolo desde Investigación o desde los miembros de un grupo y pulsa Explorar símbolo. El mapa muestra tarjetas con tipo, descripción del tipo y ubicación. Selecciona otra tarjeta para centrarla y ajusta la profundidad desde ese nodo. Nodo anterior recupera el foco previo. Las relaciones se abren por dirección y tipo. Selecciona una relación para ver su evidencia, resolución y certeza. Los mapas pueden truncarse al alcanzar los límites indicados.

En Arquitectura, selecciona un grupo del grafo o usa Centrar para navegar desde él. Las dependencias agregadas están plegadas por grupo de origen.
