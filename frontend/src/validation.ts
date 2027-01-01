export function validateRoot(value: string): string {
  const path = value.trim();
  if (!path) return 'Introduce la ruta del proyecto.';
  if (!/^(\/|[a-zA-Z]:[\\/]|\\\\[^\\]+\\[^\\]+)/.test(path)) {
    return 'Introduce una ruta absoluta.';
  }
  return '';
}

export function validateGroup(name: string, reason: string): { name: string; reason: string } {
  return {
    name: name.trim() ? '' : 'Introduce un nombre.',
    reason: reason.trim() ? '' : 'Explica el motivo del grupo.'
  };
}
