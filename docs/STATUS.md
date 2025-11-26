# STATUS – Kommunikasjonsplattform

Oversikt over implementasjonsstatus for nyhets- og kommunikasjonsmodulen.

---

## 📊 Overordnet status

**Sist oppdatert:** 2025-11-26

### Backend (Go + Chi + PostgreSQL)
- ✅ Database-skjema designet og dokumentert
- ✅ Repository pattern implementert
- ✅ RLS middleware for multi-tenant
- ✅ GET /api/news/posts (list med filtrering og stats)
- ✅ GET /api/news/posts/{id} (enkeltpost med aggregert statistikk)
- ⏳ Lokal database ikke satt opp (migrasjoner finnes, men ikke kjørt)
- ⏳ POST/PATCH/DELETE endpoints (planlagt)

### Frontend (SvelteKit 2 + Svelte 5)
- ✅ Feed-side med filtrering (kategori, prioritet, søk)
- ✅ Modal-visning av enkeltposts
- ✅ API-integrasjon for GET /api/news/posts/{id}
- ✅ Mock-data som fallback når backend ikke er tilgjengelig
- ✅ Environment-basert konfigurasjon (.env → PUBLIC_API_BASE_URL)

---

## 🎯 Hva fungerer nå

### Med mock-data (standard)
Når `PUBLIC_API_BASE_URL` er tom eller ikke satt i `frontend/.env`:
- Feed viser 5 mock-poster
- Klikk på post → modal åpner med full detalj
- Stats vises (reaksjoner, kommentarer, visninger, unike lesere)
- Ingen backend kreves

### Med ekte backend (krever setup)
Når `PUBLIC_API_BASE_URL=http://localhost:8080` i `frontend/.env`:
- Backend må kjøre (`go run ./cmd/api` i backend/)
- PostgreSQL må være oppe med migrasjoner kjørt
- Feed og modal henter data fra Go API
- X-Company-ID header sendes automatisk (dev: `11111111-1111-1111-1111-111111111111`)

---

## ✅ Implementerte endpoints

### Backend
| Endpoint | Metode | Status | Beskrivelse |
|----------|--------|--------|-------------|
| `/api/news/posts` | GET | ✅ | Henter liste med filtrering, paging, aggregerte stats |
| `/api/news/posts/{id}` | GET | ✅ | Henter enkeltpost med stats (reactions, comments, reads, uniqueReaders) |

### Frontend
| Side/Komponent | Status | Beskrivelse |
|----------------|--------|-------------|
| Feed (`/`) | ✅ | Viser alle posts, filtrering, søk |
| NewsModal | ✅ | Modal med loading/error/success states |
| PostDetail | ✅ | Viser full post med stats og metadata |
| API integration | ✅ | Støtter både mock og real backend via .env |

---

## 🔄 Ikke implementert enda

### Backend
- POST /api/news/posts (opprett post)
- PATCH /api/news/posts/{id} (rediger post)
- DELETE /api/news/posts/{id} (slett post)
- Kommentar-endpoints
- Reaksjons-endpoints
- Read receipt-endpoints
- Statistikk-endpoints
- Segment-endpoints
- JWT-autentisering (bruker X-Company-ID header midlertidig)

### Frontend
- Liste-endepunkt med paging (bruker mock nå)
- Opprettelse/redigering av posts
- Kommentarfunksjon
- Reaksjonsfunksjon (knapper er der, men gjør ingenting)
- Leselogging
- Admin-dashbord

---

## 📝 Changelog

### 2025-11-26 – Single post endpoint og modal-integrasjon
- **Backend:**
  - Implementert `GET /api/news/posts/{id}` med repository pattern
  - Returnerer Post + Stats (totalReactions, totalComments, totalReads, uniqueReaders)
  - RLS enforced, UUID-validering, 404/400/500 error handling
- **Frontend:**
  - Integrert real API-kall i NewsModal
  - Loading, error, og success states
  - Mock-fallback når PUBLIC_API_BASE_URL er tom
  - Environment-basert konfigurasjon via `.env`

### 2025-11-25 – Prosjektoppsett og list-endpoint
- Database-skjema designet (6 tabeller + RLS)
- Backend: GET /api/news/posts (list med filtrering)
- Frontend: Feed-side med mock data
- Dokumentasjon: API_DESIGN.md, BACKEND_DESIGN.md

---

## 🚀 Neste steg

1. **Database setup:** Kjøre migrasjoner lokalt for å teste backend end-to-end
2. **List-endpoint i frontend:** Bytte fra mock til real API for feed
3. **POST endpoint:** Opprett nye posts
4. **Kommentarer:** GET og POST for kommentarer
5. **Reaksjoner:** Legg til/fjern reaksjoner
6. **Read receipts:** Logg lesing av posts
7. **Admin-dashbord:** Administrasjon av posts og statistikk
