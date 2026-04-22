# Guide de Contribution - Real-Time Forum

Merci de votre intérêt pour contribuer à **Real-Time Forum** ! Ce document explique comment participer au développement du projet.

---

## Table des matières

- [Code de conduite](#code-de-conduite)
- [Comment contribuer](#comment-contribuer)
- [Signaler un bug](#signaler-un-bug)
- [Proposer une fonctionnalité](#proposer-une-fonctionnalité)
- [Soumettre du code](#soumettre-du-code)
- [Standards de code](#standards-de-code)
- [Conventions de commit](#conventions-de-commit)
- [Processus de review](#processus-de-review)

---

## Code de conduite

Ce projet est développé dans un esprit de collaboration et de respect. Nous attendons de tous les contributeurs qu'ils :

- Soient respectueux et bienveillants
- Acceptent les critiques constructives
- Se concentrent sur ce qui est le mieux pour le projet
- Fassent preuve d'empathie envers les autres membres

---

## Comment contribuer

### Types de contributions

| Type              | Description                                       |
| ----------------- | ------------------------------------------------- |
| **Bug fix**       | Correction d'un bug existant                      |
| **Feature**       | Ajout d'une nouvelle fonctionnalité               |
| **Documentation** | Amélioration de la documentation                  |
| **Refactoring**   | Amélioration du code sans changer le comportement |
| **Design**        | Création de sprites ou assets graphiques          |

---

## Signaler un bug

Avant de signaler un bug :

1. **Vérifiez** que le bug n'a pas déjà été signalé
2. **Testez** avec la dernière version du code
3. **Reproduisez** le bug de manière consistante

### Template de rapport de bug

```markdown
## Description du bug

[Description claire et concise du problème]

## Étapes pour reproduire

1. Aller sur '...'
2. Cliquer sur '...'
3. Observer l'erreur

## Comportement attendu

[Ce qui devrait se passer]

## Comportement actuel

[Ce qui se passe réellement]

## Environnement

- Navigateur : [Chrome/Firefox/Edge]
- Version : [ex: 120.0]
- OS : [Windows/macOS/Linux]
- Go version : [ex: 1.22]

## Captures d'écran

[Si applicable]

## Logs console / serveur

[Erreurs affichées dans la console F12 ou dans le terminal Go]
```

---

## Proposer une fonctionnalité

### Avant de proposer

- Vérifiez le [README](../README.md) pour voir si c'est déjà prévu
- Assurez-vous que la fonctionnalité correspond à la vision du projet (forum temps réel, pas de framework frontend)

### Template de proposition

```markdown
## Résumé

[Description courte de la fonctionnalité]

## Motivation

[Pourquoi cette fonctionnalité serait utile ?]

## Description détaillée

[Comment devrait-elle fonctionner ?]

## Alternatives considérées

[Autres approches possibles]

## Impact technique

[Fichiers/systèmes affectés — backend Go, frontend JS, DB SQLite]
```

---

## Soumettre du code

### Workflow Git

```bash
# 1. Cloner le repo
git clone https://zone01normandie.org/git/kloichot/real-time-forum.git
cd real-time-forum

# 2. Se placer sur dev (toujours partir de dev)
git checkout dev
git pull origin dev

# 3. Créer une branche selon la convention de nommage
git checkout -b feat/nom-de-la-feature

# 4. Faire vos modifications, un commit par changement logique
git add chemin/vers/fichier
git commit -m "feat(scope): description du changement"

# 5. Push la branche
git push --set-upstream origin feat/nom-de-la-feature

# 6. Créer une Pull Request vers dev via l'interface Gitea
```

### Stratégie de branches

```
main
 └── dev  ← branche principale de développement
      ├── feat/nom-feature
      ├── fix/nom-bug
      ├── refactor/nom-refacto
      └── docs/nom-doc
```

**Règles :**

- On ne travaille **jamais directement sur `main` ou `dev`**
- Toute branche part de `dev` et y revient via PR
- `main` ne reçoit que des merges stables et validés depuis `dev`

### Nommage des branches

| Préfixe     | Usage                                          | Exemple              |
| ----------- | ---------------------------------------------- | -------------------- |
| `feat/`     | Nouvelle fonctionnalité                        | `feat/websocket`     |
| `fix/`      | Correction de bug                              | `fix/session-expiry` |
| `refactor/` | Refactoring ou suppression de code mort        | `refactor/cleanup`   |
| `docs/`     | Documentation uniquement                       | `docs/contributing`  |
| `chore/`    | Tâches de maintenance (dépendances, config...) | `chore/update-deps`  |

> Le nom après le préfixe doit être en **kebab-case** (minuscules, tirets), court et descriptif.

---

## Standards de code

### Go (Backend)

- Suivre les conventions Go standard (`gofmt`)
- Nommage : `camelCase` pour les variables locales, `PascalCase` pour les exports
- Architecture en 4 couches : `domain` → `repository` → `service` → `handler`
- Handlers dans `internal/api/`, logique métier dans `internal/services/`, accès DB dans `internal/repositories/`
- Toujours vérifier les erreurs retournées
- Packages autorisés : stdlib Go, `gorilla/websocket`, `sqlite3`, `bcrypt`, `gofrs/uuid`

### JavaScript (Frontend)

- Vanilla JS uniquement — aucun framework (React, Vue, etc.)
- Nommage : `camelCase` pour fonctions et variables
- Fonctions de rendu préfixées `render*` (ex: `renderFeed`, `renderPostDetail`)
- Fonctions API préfixées `api*` (ex: `apiLogin`, `apiGetPosts`)

### Commentaires Go

- 1 ligne → `// commentaire`
- 2 lignes ou plus :
  ```go
  /*
  Première ligne.
  Deuxième ligne.
  */
  ```
- Tous les commentaires sont rédigés **en anglais**

### Règles générales

- **Indentation** : 4 espaces (JS), tabs (Go)
- **Guillemets** : Simples `'` pour JS
- **Point-virgule** : Obligatoire en JS
- Pas de `console.log` laissés en production

---

## Conventions de commit

Nous utilisons les [Conventional Commits](https://www.conventionalcommits.org/).

### Format

```
<type>(<scope>): <description>

[body optionnel]
```

### Types

| Type       | Description                           |
| ---------- | ------------------------------------- |
| `feat`     | Nouvelle fonctionnalité               |
| `fix`      | Correction de bug                     |
| `docs`     | Documentation                         |
| `style`    | Formatage (pas de changement de code) |
| `refactor` | Refactoring                           |
| `chore`    | Maintenance                           |

### Exemples

```bash
# Nouvelle fonctionnalité
git commit -m "feat(chat): support multiple simultaneous panels with per-panel state"

# Correction de bug
git commit -m "fix(chat): throttle only triggers when scrolled to top"

# Documentation
git commit -m "docs: mise à jour du CONTRIBUTING"

# Refactoring
git commit -m "refactor(posts): simplification de GetPosts avec jointure"
```

---

## Processus de review

### Checklist avant PR

- [ ] Le code suit les standards définis
- [ ] Les commits suivent les conventions
- [ ] Le serveur démarre sans erreur (`go run ./cmd/server/`)
- [ ] Pas d'erreurs dans la console navigateur
- [ ] La fonctionnalité est testée manuellement
- [ ] Les packages utilisés sont autorisés (stdlib, gorilla/websocket, sqlite3, bcrypt, gofrs/uuid)
- [ ] Aucun `console.log` de debug laissé dans le code

### Critères de review

1. **Fonctionnalité** : Le code fait ce qu'il est censé faire
2. **Sécurité** : Pas d'injection SQL, sessions correctement gérées, auth vérifiée sur les routes protégées
3. **Lisibilité** : Code clair et cohérent avec l'existant
4. **Maintenabilité** : Architecture cohérente (domain → repository → service → handler)

---

## Contact

Pour toute question :

- Ouvrez une issue sur le [dépôt](https://zone01normandie.org/git/kloichot/real-time-forum)
- Contactez les mainteneurs via Zone01 Normandie

---

**Merci de contribuer à Real-Time Forum !**
