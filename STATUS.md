# Status – Kommunikasjonsapp

**Sist oppdatert:** 27. november 2024

---

## ✅ Hva som er gjort

### Backend (Go + PostgreSQL)

#### Database
- ✅ Alle tabeller opprettet (posts, segments, post_segments, comments, reactions, read_receipts)
- ✅ Indexes og RLS-policies aktivert
- ✅ Seed-data for utviklingstesting

#### API-endepunkter implementert
- ✅ `GET /api/news/posts` – Henter liste over posts med filtrering, paginering og metadata
- ✅ `GET /api/news/posts/{id}` – Henter enkeltpost med stats
- ✅ `POST /api/news/posts/{id}/read` – Marker post som lest (204 No Content)

#### Arkitektur
- ✅ Chi router v5
- ✅ Repository pattern
- ✅ RLS middleware for multi-tenant isolasjon
- ✅ Database connection management

### Frontend (SvelteKit + Tailwind + DaisyUI)

#### Prosjektoppsett
- ✅ SvelteKit med Svelte 5 runes
- ✅ Tailwind CSS v3.4 + DaisyUI
- ✅ TypeScript konfigurert

#### Features implementert

**1. Read Receipts V1 (lokal state)**
- ✅ `readStore.ts` – Svelte store med localStorage-synk
- ✅ "Ulest"-badge i feed (blå prikk + tekst)
- ✅ Automatisk markering som lest ved åpning
- ✅ Persistens mellom sesjoner
- ⏳ Backend-integrasjon (V2) – forberedt, ikke koblet

**2. Reaksjoner V1 (lokal state)**
- ✅ `reactionsStore.ts` – Svelte store med toggle-funksjonalitet
- ✅ Tre reaksjonstyper: Like (👍), Love (❤️), Sett (😊)
- ✅ Reaksjonsknapper i modal med visuell feedback
- ✅ Oppdatert reaksjonstall i feed
- ✅ Persistens mellom sesjoner
- ⏳ Backend-integrasjon (V2) – forberedt, ikke koblet

**3. Grunnleggende UI**
- ✅ Feed-side med liste over nyheter
- ✅ Modal for full postvisning
- ✅ PostCard-komponent med badges og metadata
- ✅ Filtrering (kategori, prioritet, søk)
- ✅ Responsiv design

---

## 📋 Neste naturlige steg

### Alternativ A: Backend-integrasjon (V2) – Anbefalt
**Mål:** Koble Read Receipts og Reaksjoner til real backend

**Backend-oppgaver:**
1. Oppdater `GetPosts()` repository:
   - Legg til `hasUserRead` via EXISTS-query mot `news_read_receipts`
   - Returner `hasUserRead: boolean` per post
2. Implementer reaksjons-endepunkter:
   - `POST /api/news/posts/{id}/reactions` – Legg til reaksjon
   - `DELETE /api/news/reactions/{reactionId}` – Fjern reaksjon
   - Repository-funksjoner for reactions

**Frontend-oppgaver:**
1. Oppdater `markPostAsRead()` til å kalle backend-endepunkt
2. Oppdater `togglePostReaction()` til å kalle backend-endepunkter
3. Bruk `hasUserRead` fra API i stedet for localStorage
4. Hent reaksjoner fra API

**Fordeler:**
- ✅ Komplett funksjonalitet
- ✅ Synkronisering på tvers av enheter/nettlesere
- ✅ Real data fra database

**Estimat:** ~3-4 timer

---

### Alternativ B: Ny feature – Kommentarer
**Mål:** Implementer full kommentarfunksjonalitet

**Backend:**
- `GET /api/news/posts/{id}/comments` – Hent kommentarer
- `POST /api/news/posts/{id}/comments` – Opprett kommentar
- `DELETE /api/news/comments/{commentId}` – Slett kommentar

**Frontend:**
- Kommentarliste under post
- Kommentarform
- Real-time oppdatering

**Estimat:** ~4-5 timer

---

### Alternativ C: Admin-funksjoner
**Mål:** Side for å opprette og redigere nyheter

**Backend:**
- `POST /api/news/posts` – Opprett post
- `PATCH /api/news/posts/{id}` – Oppdater post
- `DELETE /api/news/posts/{id}` – Slett post

**Frontend:**
- Admin-dashbord
- Opprettelsesform
- Redigeringsmodus
- Segmentvelger

**Estimat:** ~5-6 timer

---

## 🔧 Teknisk info

### Backend
**Kjøring:**
```bash
cd backend
go run cmd/api/main.go
```
**API tilgjengelig på:** http://localhost:8080

**Database-migrasjon:**
```bash
psql -U postgres -d kommunikasjon -f backend/migrations/001_create_news_tables.sql
psql -U postgres -d kommunikasjon -f backend/migrations/002_simplify_read_receipts.sql
```

### Frontend
**Kjøring:**
```bash
cd frontend
npm run dev
```
**App tilgjengelig på:** http://localhost:5173 (eller annen port)

**Type-sjekk:**
```bash
npm run check
```

---

## 📝 Notater

### Backend
- RLS (Row Level Security) er aktivert på alle tabeller
- Middleware setter `app.current_company_id` per request
- Dev-modus: Bruk `X-Company-ID` og `X-User-ID` headers for testing
- Seed-data matcher UUID: `11111111-1111-1111-1111-111111111111`

### Frontend
- Bruker Svelte 5 runes (`$state`, `$derived`, `$effect`)
- Mock-data som default (kan kobles til backend via `PUBLIC_API_BASE_URL`)
- localStorage-nøkler:
  - `news_read_state` – Read receipts
  - `news_reactions_state` – Reaksjoner

### Senere utvidelser (ikke prioritert nå)
- Obligatorisk lesing (requires_acknowledgement)
- E-post/Teams-varsler for critical posts
- Grupper og custom segments
- AI-sammendrag
- Arkivering/levetid (expires_at)

---

## 🎯 Mål videre

1. **Kort sikt:** Fullfør backend-integrasjon (V2) for Read Receipts og Reaksjoner
2. **Mellomlang sikt:** Implementer Kommentarer og Admin-funksjoner
3. **Lang sikt:** Integrer med Elkonor monorepo under `apps/nyheter`
