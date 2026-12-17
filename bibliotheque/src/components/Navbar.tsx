import React from 'react';
import { Search, LogIn, Menu, X } from 'lucide-react';

export default function Navbar({ onSearch }: { onSearch: (value: string) => void }) {
  const [isMenuOpen, setIsMenuOpen] = React.useState(false);
  const [query, setQuery] = React.useState('');

  function submitSearch(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    onSearch(query.trim());
  }

  return (
    <nav className="bg-white shadow-lg">
      <div className="max-w-7xl mx-auto px-4">
        <div className="flex justify-between h-16">
          <div className="flex items-center">
            <h1 className="text-2xl font-bold text-blue-600">Groupe CEFIAT</h1>
          </div>

          {/* Desktop Navigation */}
          <div className="hidden md:flex items-center space-x-8">
            <form className="relative" onSubmit={submitSearch}>
              <input
                type="text"
                placeholder="Rechercher..."
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                className="w-64 px-4 py-2 rounded-lg border border-gray-300 focus:outline-none focus:ring-2 focus:ring-blue-500"
              />
              <button aria-label="Rechercher" className="absolute right-3 top-2.5 text-gray-400"><Search className="h-5 w-5" /></button>
            </form>
            <button className="flex items-center space-x-2 px-4 py-2 rounded-lg bg-blue-600 text-white hover:bg-blue-700 transition">
              <LogIn className="h-5 w-5" />
              <span>Connexion</span>
            </button>
          </div>

          {/* Mobile menu button */}
          <div className="md:hidden flex items-center">
            <button
              onClick={() => setIsMenuOpen(!isMenuOpen)}
              className="text-gray-500 hover:text-gray-600"
            >
              {isMenuOpen ? (
                <X className="h-6 w-6" />
              ) : (
                <Menu className="h-6 w-6" />
              )}
            </button>
          </div>
        </div>
      </div>

      {/* Mobile menu */}
      {isMenuOpen && (
        <div className="md:hidden">
          <div className="px-2 pt-2 pb-3 space-y-1">
            <form className="p-2" onSubmit={(event) => { submitSearch(event); setIsMenuOpen(false); }}>
              <input
                type="text"
                placeholder="Rechercher..."
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                className="w-full px-4 py-2 rounded-lg border border-gray-300 focus:outline-none focus:ring-2 focus:ring-blue-500"
              />
            </form>
            <button className="w-full flex items-center justify-center space-x-2 px-4 py-2 rounded-lg bg-blue-600 text-white hover:bg-blue-700 transition">
              <LogIn className="h-5 w-5" />
              <span>Connexion</span>
            </button>
          </div>
        </div>
      )}
    </nav>
  );
}
