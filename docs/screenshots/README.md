# Verification Screenshots

Organized by milestone so screenshots stay easy to browse and keep the repo root clean.

## Naming Convention
- Folder: `<number>-<feature>/` (matches build order)
- File: `<short-kebab-description>.png` (or `.jpg`)
- Commit type: `docs: add <feature> verification screenshot`

> **Tip:** Local dev screenshots are fine to commit here—just never commit screenshots containing **production** API keys, passwords, or `.env` files.

## Index

### 01 — Users & API Key Auth
- [POST /v1/users (201), unauthenticated GET /v1/users (401), authenticated GET /v1/users (200)](./01-users-auth/users-post-get-auth.jpg)
