import type { ResourcePage } from './types';

const apiBase = (import.meta.env.VITE_API_URL ?? '').replace(/\/$/, '');
const demoResources: ResourcePage['items'] = [
  { id: 1, title: 'Comptabilité générale : notions fondamentales', description: 'Introduction aux principes comptables, aux écritures courantes et à la lecture des états financiers.', author: 'Équipe pédagogique', type: 'book', subject: 'Finance - Comptabilité', level: 'Université - Licence', year: 2025, file_url: '', uploader_id: 1, created_at: '2025-09-01T00:00:00Z' },
  { id: 2, title: 'Examen de réseaux informatiques', description: 'Sujet de démonstration couvrant les modèles réseau, l’adressage IP et les principaux protocoles.', author: 'Équipe pédagogique', type: 'exam', subject: 'Réseau télécoms', level: 'Université - Licence', year: 2025, file_url: '', uploader_id: 1, created_at: '2025-09-02T00:00:00Z' },
  { id: 3, title: 'Algorithmique et programmation', description: 'Support de cours de démonstration sur les structures de contrôle, les fonctions et les tableaux.', author: 'Équipe pédagogique', type: 'course', subject: 'Développement', level: 'Lycée - Terminale', year: 2025, file_url: '', uploader_id: 1, created_at: '2025-09-03T00:00:00Z' },
  { id: 4, title: 'Gestion des ressources humaines', description: 'Repères sur le recrutement, la formation et le suivi des compétences.', author: 'Équipe pédagogique', type: 'book', subject: 'Gestion ressources humaines', level: 'Université - Licence', year: 2024, file_url: '', uploader_id: 1, created_at: '2025-09-04T00:00:00Z' },
  { id: 5, title: 'English for professional communication', description: 'Exercices de démonstration pour développer la communication écrite en anglais professionnel.', author: 'Équipe pédagogique', type: 'course', subject: 'Anglais', level: 'Université - Licence', year: 2025, file_url: '', uploader_id: 1, created_at: '2025-09-05T00:00:00Z' },
  { id: 6, title: 'Droit des affaires : évaluation', description: 'Questions de démonstration sur les contrats et les formes juridiques des entreprises.', author: 'Équipe pédagogique', type: 'exam', subject: 'Droit des affaires', level: 'Université - Master', year: 2025, file_url: '', uploader_id: 1, created_at: '2025-09-06T00:00:00Z' },
];

function searchDemo(filters: { q: string; subject: string; level: string }): ResourcePage {
  const query = filters.q.trim().toLocaleLowerCase();
  const items = demoResources.filter((resource) => {
    const matchesText = !query || `${resource.title} ${resource.author} ${resource.description} ${resource.subject}`.toLocaleLowerCase().includes(query);
    return matchesText && (!filters.subject || resource.subject === filters.subject) && (!filters.level || resource.level === filters.level);
  });
  return { items, total: items.length, limit: items.length, offset: 0 };
}

export async function searchResources(filters: {
  q: string;
  subject: string;
  level: string;
}): Promise<ResourcePage> {
  // GitHub Pages is static. Use demonstrative metadata there until a hosted API URL is configured.
  if (import.meta.env.PROD && !apiBase) return searchDemo(filters);

  const params = new URLSearchParams();
  if (filters.q) params.set('q', filters.q);
  if (filters.subject) params.set('subject', filters.subject);
  if (filters.level) params.set('level', filters.level);
  params.set('limit', '100');

  const response = await fetch(`${apiBase}/api/v1/resources?${params}`);
  if (!response.ok) throw new Error(`Erreur API (${response.status})`);
  return response.json() as Promise<ResourcePage>;
}
