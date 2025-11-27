# CLAUDE – Arbeidsinstruks

Dette prosjektet er et utviklingsområde for å lage en ny app for internkommunikasjon (nyheter, meldinger, segmenterte varsler) som senere skal inn i Elkonor monorepoet.

## 📌 Mål

Hjelp meg å utvikle:
- SvelteKit frontend
- Go backend (API)
- PostgreSQL database med RLS (multi-tenant)
- Datamodell og struktur
- Komponenter, sider og logikk
- Filstruktur som matcher Elkonor sitt monorepo

Jeg er ikke utvikler, så svar gjerne med konkrete steg jeg skal gjøre, kodeeksempler som kan limes inn, og forklaringer som er enkle å forstå.

## 📦 Teknologistandard som skal følges

Når du genererer kode, bruk alltid:

**Frontend:**
- **SvelteKit (TypeScript)**
- **Tailwind CSS + DaisyUI**
- **Design tokens som matcher Elkonor-style (kan mockes i starten)**
- Svelte 5 runes (`$state`, `$derived`, `$effect`)
- Mappeorganisering som i Elkonor monorepo:
  - `src/routes/...`
  - `src/lib/components/...`
  - `src/lib/api/...`
  - `src/lib/types/...`

**Backend:**
- **Go** (Chi v5 router)
- **PostgreSQL** med RLS (Row Level Security)
- Repository-pattern
- API-endepunkter følger spesifikasjonen i `docs/API_DESIGN.md`

## 🧱 Integrasjon med Elkonor monorepo (senere)

Når prosjektet skal flyttes inn i Monorepoet:
- Plasseres under `apps/nyheter`
- Auth hentes fra administrasjon-appen via JWT
- Backend implementeres i `services/api` i Go
- PostgreSQL + RLS brukes for multi-tenant

## ✨ Hvordan du skal jobbe

Når jeg ber om kode:
- generer komplette filer, ikke bare utdrag
- inkluder alle nødvendige imports
- bruk tydelig struktur og forklar kort hva filen gjør
- legg til kommentarer der det hjelper forståelsen

Når jeg ber om implementering av en ny feature:
- foreslå filendringer
- gi patch-format om det er hensiktsmessig
- sørg for konsekvent struktur i hele prosjektet

## 🔒 Viktig

- Ikke lag features som ikke står i KRAVSPES.md før jeg ber om det.
- Ikke introduser teknologier som ikke finnes i Elkonor sin stack.

## 🔧 Lokal utvikling

Dette prosjektet kjører **lokalt** under utvikling:

1. **Database**: PostgreSQL i Docker (via docker-compose.yml)
2. **Backend**: Go-server på `localhost:8080` (kjører lokalt)
3. **Frontend**: SvelteKit på `localhost:5173` (kjører lokalt)

Når prosjektet er klart, flyttes det inn i Elkonor monorepoet og settes opp med sky-infrastruktur.

## 🟦 Utviklingsstatus

**Implementert:**
- ✅ SvelteKit-prosjekt i `frontend/`
- ✅ Filstruktur for feed-side og modal
- ✅ Typer (`Post`, `Comment`, `Segment` osv.)
- ✅ Mock-data og API-integrasjon
- ✅ Go backend med repository-pattern
- ✅ SQL-migrasjoner for tabeller

**Neste steg:**
- ⏳ Lage docker-compose.yml for PostgreSQL
- ⏳ Starte database i Docker
- ⏳ Kjøre migrasjoner
- ⏳ Teste backend + frontend sammen lokalt
