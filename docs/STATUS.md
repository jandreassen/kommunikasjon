# STATUS – Kommunikasjonsapp

**Sist oppdatert:** 2025-11-27  
**Formål:** Oversikt over status for utviklingen av nyhets- og kommunikasjonsmodulen (backend + frontend).

---

# ✅ Overordnet status

## Backend (Go + PostgreSQL)
- Alle tabeller implementert (posts, comments, reactions, segments, post_segments, read_receipts)
- RLS aktivert og middleware for multi-tenant isolasjon
- Repository-pattern komplett
- GET /api/news/posts (liste m/ filtrering, paging, metadata)
- GET /api/news/posts/{id} (enkeltpost m/ stats)
- POST /api/news/posts/{id}/read (read receipt)
- Seed-data for dev
- Chi v5 router + strukturert API

**Gjenstår:**
- Reaksjons-endepunkter (POST/DELETE)
- Kommentar-endepunkter (GET/POST/DELETE)
- POST/PATCH/DELETE posts (admin)
- Statistikkendepunkter
- JWT-autentisering (erstatter X-Company-ID)

---

## Frontend (SvelteKit 2 + Svelte 5)
- Feed-side med filtrering, søk og responsiv layout
- Modal for full postvisning
- Mock-data fallback
- API-integrasjon for GET /posts og GET /posts/{id}
- Read receipts V1 (localStorage-basert)
- Reaksjoner V1 (localStorage-basert)
- Svelte runes ($state, $derived, $effect)
- Tailwind + DaisyUI

**Gjenstår:**
- Reell backend-integrasjon for read receipts
- Reell backend-integrasjon for reaksjoner
- Kommentarer (UI + API)
- Admin-dashbord (opprett/rediger)
- Paging i feed

---

# 🎯 Hva fungerer nå

## Med mock-data
- Full feed
- Modal med stats
- Lesestatus og reaksjoner via localStorage
- Fungerer helt uten backend

## Med backend
- GET /posts + GET /posts/{id}
- Read receipts via POST /posts/{id}/read
- RLS gjennom X-Company-ID (dev)
- Krever migrasjoner kjørt og backend oppe

---

# 🧩 Implementerte API-endepunkter

| Endpoint | Metode | Status | Beskrivelse |
|----------|--------|--------|-------------|
| `/api/news/posts` | GET | ✅ | Liste med filtrering/paging/stats |
| `/api/news/posts/{id}` | GET | ✅ | Enkeltpost med aggregert statistikk |
| `/api/news/posts/{id}/read` | POST | ✅ | Marker som lest (creates read_receipt) |

---

# 📚 Implementerte frontend-komponenter

| Komponent / Side | Status | Beskrivelse |
|------------------|--------|-------------|
| Feed (`/`) | ✅ | Liste med filtrering + søk |
| PostCard | ✅ | Kortvisning m/ badges |
| NewsModal | ✅ | Full post, loading/error/success |
| reactionsStore | ✅ | Lokal toggle av reaksjoner |
| readStore | ✅ | Lokal leselogikk |
| API integration | ✅ | Mock + real backend via PUBLIC_API_BASE_URL |

---

# 🔄 Ikke implementert (men planlagt)

## Backend
- Reaksjoner (POST/DELETE)
- Kommentarer (GET/POST/DELETE)
- Opprett/rediger/slett post
- Segment-administrasjon
- Utvidet statistikk
- JWT-basert auth

## Frontend
- Kommentarer med UI
- Reell backend for read + reactions
- Admin-grensesnitt
- Paging i feed
- Admin-dashbord for statistikk og segmenter

---

# 📋 Neste naturlige steg

## Alternativ A – **Backend-integrasjon for Read & Reactions (V2)** *(anbefalt)*

### Backend
1. Legg til `hasUserRead` i GET /posts
2. Implementer reaksjons-endepunkter:
   - `POST /api/news/posts/{id}/reactions`
   - `DELETE /api/news/reactions/{reactionId}`

### Frontend
1. Koble `markPostAsRead()` mot backend
2. Koble `toggleReaction()` mot backend
3. Bruk `hasUserRead` og `userReactions` fra API
4. Fjerne lokal persistens logikk

**Estimat:** ~3–4 timer

---

## Alternativ B – Kommentarer
Backend + UI for full kommentarflyt.  
**Estimat:** ~4–5 timer.

## Alternativ C – Admin-funksjoner
Opprette, redigere og slette poster + segmentvalg.  
**Estimat:** ~5–6 timer.

---

# 🔧 Teknisk kjøreinfo

## Forutsetninger (må være på plass)
- **Docker installert** (anbefalt for database)
- **Database kjørende** (via Docker Compose)
- **Migrasjoner kjørt** (se nedenfor)

## Database-oppsett (første gang)

### Alternativ A: Docker (anbefalt)
```bash
# Start PostgreSQL i Docker
docker compose up -d

# Kjør migrasjoner
docker exec -i kommunikasjon-db psql -U postgres -d kommunikasjon < backend/migrations/001_create_news_tables.sql
docker exec -i kommunikasjon-db psql -U postgres -d kommunikasjon < backend/migrations/002_simplify_read_receipts.sql
docker exec -i kommunikasjon-db psql -U postgres -d kommunikasjon < backend/migrations/seed_dev_data.sql
```

### Alternativ B: Lokal PostgreSQL
```bash
# Opprett database
createdb kommunikasjon

# Kjør migrasjoner i riktig rekkefølge
psql -U postgres -d kommunikasjon -f backend/migrations/001_create_news_tables.sql
psql -U postgres -d kommunikasjon -f backend/migrations/002_simplify_read_receipts.sql
psql -U postgres -d kommunikasjon -f backend/migrations/seed_dev_data.sql
```

## Backend
```bash
cd backend
go run cmd/api/main.go
# API: http://localhost:8080
```

## Frontend
```bash
cd frontend
npm run dev
# App: http://localhost:5173
```

📝 Notater
Backend

RLS aktiv på alle tabeller

Middleware setter app.current_company_id

Dev: bruk X-Company-ID og X-User-ID headers

Seed-data matcher UUID for dev-selskap

Frontend

Svelte 5 runes

localStorage keys:

news_read_state

news_reactions_state

Mock-fallback som default

🎯 Mål videre

Full backend-integrasjon for Read & Reactions

Kommentarer

Admin-dashbord

Integrere prosjektet inn i Elkonor monorepo (apps/nyheter)