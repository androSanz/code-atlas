# Documentación de CodeAtlas

Orden de lectura según las dependencias de implementación. Las fases describen el producto actual y sus límites. El backlog conserva los identificadores CA del MVP.

| Orden | Etapa | Lectura |
| --- | --- | --- |
| 0 | Planificación | [Propuesta del MVP](propuesta-arquitectura-mvp.md) · [Backlog y criterios](backlog-mvp.md) |
| 1 | Diseño | [Arquitectura](01-diseno/arquitectura.md) · [Dominio](01-diseno/modelo-dominio.md) · [Proyección](01-diseno/proyeccion-arquitectonica.md) · [Decisiones](01-diseno/decisiones/002-frontend.md) · [Dependencias](01-diseno/dependencias.md) |
| 2 | Descubrimiento y análisis | [Análisis TS/JS](02-analisis/analisis-tsjs.md) |
| 3 | Grafo y persistencia | [Grafo y capturas](03-grafo/grafo-y-snapshots.md) |
| 4 | Investigación | [Búsqueda, impacto, flujos y revisiones](04-investigacion/guia.md) |
| 5 | API e interfaz | [API](05-interfaz/api.md) · [Explorador](05-interfaz/api-y-explorador.md) · [Frontend](05-interfaz/frontend.md) |
| 6 | Intercambio | [Comparación y exportación](06-intercambio/comparacion-y-exportacion.md) |
| 7 | Uso | [Guía de usuario](07-uso/guia-usuario.md) |
| 8 | Verificación | [Pruebas](08-verificacion/pruebas.md) · [Seguridad](08-verificacion/seguridad.md) · [Uso sin red](08-verificacion/uso-sin-red.md) · [Rendimiento](08-verificacion/rendimiento.md) · [Guía de verificación](08-verificacion/guia-verificacion.md) |
| 9 | Historial | [Informes y rondas de trabajo](09-historico/README.md) |

Las etapas 4 y 6 amplían el MVP. La interfaz consume las consultas y el intercambio mediante la API local. Las decisiones se conservan en [ADR](01-diseno/decisiones/001-proyecciones.md), junto a las demás decisiones de diseño.
