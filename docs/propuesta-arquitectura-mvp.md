# Alcance del MVP

CodeAtlas analiza estáticamente proyectos TypeScript y JavaScript mediante una CLI y un servidor web local. C# queda fuera del alcance. El análisis lee el proyecto y conserva evidencia, ubicación y certeza de las relaciones. Las referencias ambiguas quedan identificadas como probables o sin resolver.

El producto funciona sin servicios remotos. No ejecuta herramientas ni código del proyecto inspeccionado. Las capturas y exportaciones se guardan fuera de su raíz.

## Diseño vigente

El núcleo Go es independiente de la interfaz y de Tree-sitter. Los adaptadores extraen sintaxis y el resolvedor construye relaciones conservadoras. El grafo validado alimenta capturas, consultas, proyecciones y exportaciones. La interfaz local utiliza Svelte y Cytoscape.

- [Arquitectura](01-diseno/arquitectura.md)
- [Modelo y procedencia](01-diseno/modelo-dominio.md)
- [Cobertura del análisis](02-analisis/analisis-tsjs.md)
- [Decisiones y dependencias](01-diseno/dependencias.md)
- [Backlog y estado](backlog-mvp.md)

## Criterios de aceptación

| ID | Criterio verificable |
| --- | --- |
| AC-01 | Ejecutar análisis, exploración, comparación y exportación con red deshabilitada. |
| AC-02 | Comparar hashes y árbol de archivos antes y después; verificar que no se crearon archivos dentro de la raíz. |
| AC-03 | Detectar proyectos TS y JS en fixtures sin Git, incluidas rutas con espacios y Unicode. |
| AC-04 | Comparar grafos esperados para imports, exports, referencias de módulos, declaraciones y llamadas soportadas. |
| AC-05 | Sobrecargas, referencias dinámicas y configuración no soportada quedan probables o sin resolver con motivo. |
| AC-06 | Navegar, buscar, filtrar, expandir y consultar impacto sin cargar todo el grafo en pantalla. |
| AC-07 | Cada relación conserva ubicación válida, detector, regla y certeza; comprobar rangos con Unicode y CRLF. |
| AC-08 | Comparar altas, bajas y cambios de evidencia; avisar cambios de configuración y capturas parciales. |
| AC-09 | Validar JSON contra su esquema, GraphML como XML y su estructura, y DOT/Mermaid con fixtures y validadores en pruebas. |
| AC-10 | Ejecutar pruebas nativas en Windows, Linux y macOS sobre las arquitecturas publicadas. |
| AC-11 | Interrupciones de escritura no publican snapshots incompletos; el índice se reconstruye. |
| AC-12 | Rechazar escapes de ruta, orígenes HTTP no autorizados y destinos de escritura dentro del proyecto. |

Las pruebas de exportación que requieran herramientas externas se ejecutarán en el entorno de desarrollo, sin imponerlas al usuario final. Se usarán pruebas unitarias, fixtures de integración, pruebas de propiedad o fuzzing del lector de configuración y parsers de exportación, y pruebas de extremo a extremo sobre binarios distribuidos.

## Distribución y rendimiento

La validación nativa de Windows, Linux y macOS sigue el alcance de CA-01 y CA-07. Las metas de evaluación originales son 5.000 archivos y unas 500.000 líneas en menos de 60 segundos y menos de 1 GB de memoria máxima. El objetivo de reanálisis inferior a 10 segundos depende de una futura caché validada. Consultar [mediciones disponibles](08-verificacion/rendimiento.md).

Las verificaciones se documentan en [pruebas](08-verificacion/pruebas.md) y la [guía de verificación](08-verificacion/guia-verificacion.md).
