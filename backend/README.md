# Bibliothèque numérique — API Go

API REST Go 1.23, PostgreSQL 17 et JSON. Ouvrir ce dossier dans VS Code. Les ressources sont des métadonnées et un `file_url`; le stockage réel des fichiers et l'authentification sont à connecter à un fournisseur/IdP avant une mise en production. Pour le prototype, l'identité est transmise par `X-User-ID` et le rôle par `X-User-Role` (`teacher`). Ne publiez pas directement l'API avec ces en-têtes non signés.

## Démarrer avec Docker

`docker compose up --build` démarre PostgreSQL puis l'API sur `http://localhost:8080`. Au démarrage, l'API applique le schéma idempotent à la base de données. L'API seule peut être lancée avec `DATABASE_URL=... go run ./cmd/api`.

Le fichier `../render.yaml` décrit un déploiement Render de l'API et de PostgreSQL à partir de la racine du dépôt. Dans Render, créer un Blueprint depuis ce dépôt. Après création du service, ajouter la variable du dépôt GitHub `VITE_API_URL` avec l'URL HTTPS de l'API, puis relancer l'action Pages pour connecter le site publié à l'API distante.

## Interface web

Le frontend React/Vite se trouve dans `../bibliotheque/` du dépôt. Depuis ce dossier, exécuter `npm run dev`; Vite transmet `/api` à `http://localhost:8080` par défaut (configurable avec `VITE_API_PROXY`). `VITE_API_URL` permet de définir l'origine de l'API pour un build déployé. Le catalogue, la recherche texte, le filtrage par matière/niveau et les liens de consultation utilisent l'API backend.

## Routes

| Méthode et route | Usage |
|---|---|
| `GET /health` | état du serveur |
| `GET /api/v1/resources?q=&type=&subject=&level=&limit=&offset=` | recherche multicritère paginée |
| `GET /api/v1/resources/{id}` | détail et enregistrement de consultation si l'en-tête utilisateur est fourni |
| `POST /api/v1/resources` | dépôt enseignant (`X-User-ID`, `X-User-Role: teacher`) |
| `PUT, DELETE /api/v1/resources/{id}` | mise à jour/suppression par son enseignant propriétaire |
| `PUT /api/v1/resources/{id}/favorite` | `{ "favorite": true }`, utilisateur requis |
| `GET /api/v1/me/favorites`, `GET /api/v1/me/history` | données personnelles, utilisateur requis |
| `GET /api/v1/teacher/stats` | consultations des documents déposés par l'enseignant |

Exemple de création: `curl -X POST localhost:8080/api/v1/resources -H 'Content-Type: application/json' -H 'X-User-ID: 42' -H 'X-User-Role: teacher' -d '{"title":"Algèbre — examen","type":"exam","subject":"Mathématiques","level":"L1","year":2025,"file_url":"https://example.org/exam.pdf"}'`.

## Tests

Exécuter `go test ./...`. Les tests de handlers ne nécessitent pas PostgreSQL; les requêtes SQL peuvent être exercées avec le service PostgreSQL Docker. Le Go toolchain est requis localement.
