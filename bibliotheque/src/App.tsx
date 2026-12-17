import { useCallback, useEffect, useState } from 'react';
import { BookOpen, FileText, GraduationCap, Loader2, Search } from 'lucide-react';
import Navbar from './components/Navbar';
import { searchResources } from './api';
import type { Resource } from './types';

const subjects = [
  'Finance - Comptabilité', 'Réseau télécoms', 'Développement',
  'Gestion ressources humaines', 'Anglais', 'Gestion projet',
  'Marketing Digital', 'Droit des affaires', 'Économie',
];
const levels = [
  'Collège - 6ème', 'Collège - 5ème', 'Collège - 4ème', 'Collège - 3ème',
  'Lycée - Seconde', 'Lycée - Première', 'Lycée - Terminale',
  'Université - Licence', 'Université - Master',
];

function App() {
  const [resources, setResources] = useState<Resource[]>([]);
  const [query, setQuery] = useState('');
  const [subject, setSubject] = useState('');
  const [level, setLevel] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const loadResources = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const page = await searchResources({ q: query, subject, level });
      setResources(page.items);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'Impossible de charger les ressources.');
    } finally {
      setLoading(false);
    }
  }, [query, subject, level]);

  useEffect(() => { void loadResources(); }, [loadResources]);

  return (
    <div className="min-h-screen bg-gray-50">
      <Navbar onSearch={setQuery} />
      <main className="mx-auto max-w-7xl px-4 py-8">
        <header className="mb-12 text-center">
          <GraduationCap className="mx-auto mb-4 h-16 w-16 text-blue-600" />
          <h1 className="mb-4 text-4xl font-bold text-gray-900">Bienvenue sur notre bibliothèque numérique</h1>
          <p className="mx-auto max-w-2xl text-xl text-gray-600">Consultez et recherchez les ressources pédagogiques du Groupe CEFIAT.</p>
        </header>

        <section className="mb-12" aria-labelledby="subjects-title">
          <h2 id="subjects-title" className="mb-5 text-2xl font-semibold text-gray-900">Parcourir par matière</h2>
          <div className="flex flex-wrap gap-2">
            <button onClick={() => setSubject('')} className={`rounded-full px-4 py-2 text-sm ${!subject ? 'bg-blue-600 text-white' : 'bg-white text-gray-700 shadow-sm'}`}>Toutes</button>
            {subjects.map((name) => <button key={name} onClick={() => setSubject(subject === name ? '' : name)} className={`rounded-full px-4 py-2 text-sm ${subject === name ? 'bg-blue-600 text-white' : 'bg-white text-gray-700 shadow-sm hover:bg-blue-50'}`}>{name}</button>)}
          </div>
        </section>

        <section className="mb-10" aria-labelledby="levels-title">
          <h2 id="levels-title" className="mb-4 text-2xl font-semibold text-gray-900">Filtrer par niveau</h2>
          <select aria-label="Niveau scolaire" value={level} onChange={(event) => setLevel(event.target.value)} className="w-full max-w-sm rounded-lg border border-gray-300 bg-white px-4 py-3">
            <option value="">Tous les niveaux</option>
            {levels.map((item) => <option key={item} value={item}>{item}</option>)}
          </select>
        </section>

        <section aria-labelledby="resources-title">
          <div className="mb-5 flex items-center justify-between gap-4">
            <h2 id="resources-title" className="text-2xl font-semibold text-gray-900">Ressources pédagogiques</h2>
            {!loading && <span className="text-sm text-gray-500">{resources.length} ressource(s)</span>}
          </div>
          {import.meta.env.PROD && !import.meta.env.VITE_API_URL && !error && <p className="mb-4 rounded-lg border border-blue-100 bg-blue-50 px-4 py-3 text-sm text-blue-900">Mode démonstration : les métadonnées sont fictives. Les PDF réels seront ajoutés ultérieurement.</p>}
          {loading ? <div className="flex items-center gap-2 py-12 text-gray-600"><Loader2 className="h-5 w-5 animate-spin" />Chargement du catalogue…</div> : error ? (
            <div role="alert" className="rounded-lg border border-amber-200 bg-amber-50 p-5 text-amber-900"><p>{error}. Vérifiez que l’API Go est démarrée.</p><button onClick={() => void loadResources()} className="mt-3 font-semibold underline">Réessayer</button></div>
          ) : resources.length === 0 ? (
            <div className="rounded-xl bg-white p-10 text-center text-gray-600 shadow-sm"><Search className="mx-auto mb-3 h-8 w-8 text-gray-400" /><p>Aucune ressource ne correspond à ces critères.</p></div>
          ) : (
            <div className="grid grid-cols-1 gap-5 md:grid-cols-2 lg:grid-cols-3">
              {resources.map((resource) => <article key={resource.id} className="flex flex-col rounded-xl bg-white p-6 shadow-sm">
                <div className="mb-4 flex items-center gap-3 text-blue-600">{resource.type === 'book' ? <BookOpen className="h-6 w-6" /> : <FileText className="h-6 w-6" />}<span className="text-sm font-medium uppercase">{resource.type === 'book' ? 'Livre' : resource.type === 'exam' ? 'Examen' : resource.type}</span></div>
                <h3 className="text-lg font-semibold text-gray-900">{resource.title}</h3>
                {resource.author && <p className="mt-1 text-sm text-gray-600">{resource.author}</p>}
                {resource.description && <p className="mt-3 line-clamp-3 text-sm text-gray-600">{resource.description}</p>}
                <div className="mt-4 flex flex-wrap gap-2 text-xs text-gray-500">{resource.subject && <span className="rounded-full bg-gray-100 px-3 py-1">{resource.subject}</span>}{resource.level && <span className="rounded-full bg-gray-100 px-3 py-1">{resource.level}</span>}{resource.year > 0 && <span className="rounded-full bg-gray-100 px-3 py-1">{resource.year}</span>}</div>
                {resource.file_url ? <a href={resource.file_url} target="_blank" rel="noreferrer" className="mt-5 inline-flex w-fit items-center rounded-lg bg-blue-600 px-4 py-2 text-sm font-semibold text-white hover:bg-blue-700">Consulter le document</a> : <span className="mt-5 inline-flex w-fit items-center rounded-lg bg-gray-100 px-4 py-2 text-sm font-medium text-gray-500">PDF à venir</span>}
              </article>)}
            </div>
          )}
        </section>
      </main>
    </div>
  );
}

export default App;
