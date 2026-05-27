# Contributing Guide - Social Network

## Table of contents

- [How to contribute](#how-to-contribute)
- [Branch strategy](#branch-strategy)
- [Commit conventions](#commit-conventions)
- [Code standards](#code-standards)
- [PR checklist](#pr-checklist)

---

## How to contribute

```bash
# 1. Clone the repo
git clone https://zone01normandie.org/git/kloichot/social-network.git
cd social-network

# 2. Always branch from dev
git checkout dev
git pull origin dev

# 3. Create a branch following naming conventions
git checkout -b feat/your-feature-name

# 4. Commit one logical change at a time
git add path/to/file
git commit -m "feat(scope): short description"

# 5. Push and open a Pull Request toward dev
git push --set-upstream origin feat/your-feature-name
```

---

## Branch strategy

```
main
 └── dev  ← main development branch
      ├── feat/feature-name
      ├── fix/bug-name
      ├── refactor/scope
      └── docs/topic
```

- Never work directly on `main` or `dev`
- Every branch starts from `dev` and comes back via PR
- `main` only receives stable, validated merges from `dev`

### Branch naming

| Prefix      | Usage                       | Example              |
|-------------|-----------------------------|----------------------|
| `feat/`     | New feature                 | `feat/followers`     |
| `fix/`      | Bug fix                     | `fix/session-expiry` |
| `refactor/` | Refactoring                 | `refactor/ws-hub`    |
| `docs/`     | Documentation only          | `docs/contributing`  |
| `chore/`    | Maintenance (deps, config)  | `chore/update-deps`  |

Branch names must be **kebab-case** (lowercase, hyphens), short and descriptive.

---

## Commit conventions

We follow [Conventional Commits](https://www.conventionalcommits.org/).

### Format

```
<type>(<scope>): <description>
```

### Types

| Type       | Description                       |
|------------|-----------------------------------|
| `feat`     | New feature                       |
| `fix`      | Bug fix                           |
| `docs`     | Documentation                     |
| `refactor` | Refactoring, no behavior change   |
| `chore`    | Maintenance                       |
| `remove`   | Deleting unused code or files     |
| `update`   | Updating existing file or config  |

### Examples

```bash
git commit -m "feat(followers): add follow request for private profiles"
git commit -m "fix(auth): handle expired session on page refresh"
git commit -m "remove: category domain type, not needed in social-network"
git commit -m "update: rename Go module from forum to social-network"
```

---

## Code standards

### Go (Backend)

- Follow standard Go conventions (`gofmt`)
- Naming: `camelCase` for local variables, `PascalCase` for exports
- Layered architecture: `domain` → `repository` → `service` → `handler`
- Always check returned errors
- Allowed packages: stdlib, `gorilla/websocket`, `golang-migrate`, `sqlite3`, `bcrypt`, `gofrs/uuid` or `google/uuid`
- Comments written in **English**

### React (Frontend)

- Components in `PascalCase` (e.g. `PostCard`, `UserProfile`)
- Hooks prefixed with `use` (e.g. `useAuth`, `usePosts`)
- API calls isolated in a dedicated service/api layer
- No inline styles — use CSS modules or a consistent styling approach

### General

- Indentation: tabs (Go), 2 spaces (JS/React)
- No debug `console.log` left in production code
- No commented-out code committed — use git history instead

---

## PR checklist

- [ ] Code follows the standards above
- [ ] Commits follow conventions
- [ ] Server starts without errors (`go run ./cmd/server/`)
- [ ] Feature tested manually
- [ ] No `console.log` left in the code
- [ ] Allowed packages only
- [ ] No SQL injection, sessions correctly handled, auth checked on protected routes
