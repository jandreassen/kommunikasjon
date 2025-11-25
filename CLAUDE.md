# CLAUDE – Arbeidsinstruks

Dette prosjektet er et utviklingsområde for å lage en ny app for internkommunikasjon (nyheter, meldinger, segmenterte varsler) som senere skal inn i Elkonor monorepoet.

## 📌 Mål

Hjelp meg å utvikle:
- SvelteKit frontend
- API-kontrakt (ikke backend-kode enda)
- Datamodell og struktur
- Komponenter, sider og logikk
- Filstruktur som matcher Elkonor sitt monorepo

Jeg er ikke utvikler, så svar gjerne med konkrete steg jeg skal gjøre, kodeeksempler som kan limes inn, og forklaringer som er enkle å forstå.

## 📦 Teknologistandard som skal følges

Når du genererer kode, bruk alltid:

- **SvelteKit (TypeScript)**
- **Tailwind CSS + DaisyUI**
- **Design tokens som matcher Elkonor-style (kan mockes i starten)**
- Svelte 5 runes (`$state`, `$derived`, `$effect`)
- Mappeorganisering som i Elkonor monorepo:
  - `src/routes/...`
  - `src/lib/components/...`
  - `src/lib/api/...`
  - `src/lib/types/...`

Backend skal ikke implementeres her, men API-endepunktene skal følge spesifikasjonen i `docs/API_DESIGN.md` når den er laget.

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

## 🟦 Start

Der vi starter:
1. Opprette et SvelteKit-prosjekt i `frontend/`
2. Lage filstruktur for feed-side, post-side og admin-dashbord
3. Lage typer (`Post`, `Comment`, `Segment` osv.)
4. Lage midlertidig datahåndtering med mock-data
