import type { ResourcePage } from './types';

const apiBase = (import.meta.env.VITE_API_URL ?? '').replace(/\/$/, '');

export async function searchResources(filters: {
  q: string;
  subject: string;
  level: string;
}): Promise<ResourcePage> {
  const params = new URLSearchParams();
  if (filters.q) params.set('q', filters.q);
  if (filters.subject) params.set('subject', filters.subject);
  if (filters.level) params.set('level', filters.level);
  params.set('limit', '100');

  const response = await fetch(`${apiBase}/api/v1/resources?${params}`);
  if (!response.ok) throw new Error(`Erreur API (${response.status})`);
  return response.json() as Promise<ResourcePage>;
}
