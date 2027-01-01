import type { NodeFact } from './api';

const descriptions: Record<string, [string, string]> = {
  Project: ['Proyecto', 'Agrupación de archivos de un proyecto.'],
  Module: ['Módulo', 'Unidad de código con importaciones y exportaciones.'],
  File: ['Archivo', 'Archivo de código o configuración analizado.'],
  Class: ['Clase', 'Clase declarada en el código.'],
  Interface: ['Interfaz', 'Contrato de tipos declarado en el código.'],
  Method: ['Método', 'Función asociada a una clase u objeto.'],
  Function: ['Función', 'Bloque de código declarado como función.'],
  Property: ['Propiedad', 'Miembro de datos de una clase u objeto.'],
  Variable: ['Variable', 'Nombre asociado a un valor.'],
  Type: ['Tipo', 'Declaración de tipo.'],
  Enum: ['Enumeración', 'Conjunto de valores enumerados.'],
  ExternalDependency: ['Dependencia externa', 'Dependencia declarada o referenciada por el proyecto.']
};
export function describeNode(node: Pick<NodeFact, 'kind'>): [string, string] {
  return descriptions[node.kind] ?? [node.kind, 'Elemento identificado en el grafo.'];
}
export function nodeLocation(node: NodeFact): string {
  return node.path ? node.path + (node.range ? ':' + node.range.startLine : '') : 'Sin ubicación de archivo';
}
export const relationLabels: Record<string, string> = {
  CONTAINS: 'Contiene', IMPORTS: 'Importa', EXPORTS: 'Exporta', REFERENCES: 'Referencia',
  CALLS: 'Llama', IMPLEMENTS: 'Implementa', EXTENDS: 'Extiende',
  PROJECT_REFERENCES: 'Referencia de proyecto', DEPENDS_ON: 'Depende de'
};
export const resolutionLabels: Record<string, string> = {
  confirmed: 'Confirmada', probable: 'Probable', unresolved: 'Sin resolver',
  high: 'Alta', medium: 'Media', low: 'Baja', unknown: 'Desconocida'
};
