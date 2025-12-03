# TODO – Kommunikasjonssystem
Formål: Operativ arbeidsliste som styrer utviklingsløpet lokalt fram til første staging-deploy.  
STATUS.md brukes for overordnet prosjektstatus – denne filen er for arbeidsoppgaver.

---

## 1. FASE 1 — Lokalt, live data → få kjernen 100 % tett
**Mål:** All eksisterende funksjonalitet skal fungere ende-til-ende (frontend ↔ backend ↔ database) uten mock.

### 1.1 Backend & API – verifisering
- [ ] Bekreft at frontend bruker **kun** ekte API-endepunkter (ingen mock i drift).
- [ ] Test `GET /api/news/posts` → visning i UI.
- [ ] Test `GET /api/news/posts/{id}` → detaljside og stats.
- [ ] Test RLS-logikk ved å følge request-logg og bekrefte at `SET LOCAL` kjøres per request.
- [ ] Test valideringsfeil (ugyldig UUID, manglende felt, osv.).

### 1.2 Reaksjoner
- [ ] Koble UI → API (fjern localStorage).
- [ ] Legg til reaksjon → stats oppdateres.
- [ ] Håndtering av duplikate reaksjoner (dersom implementert).

### 1.3 Kommentarer
- [ ] Visning av kommentar-liste via backend.
- [ ] Opprette kommentar → vises umiddelbart i UI.
- [ ] Feilhåndtering ved tom kommentar osv.

### 1.4 Admin – CRUD
- [ ] Opprett post via autentisert admin-del.
- [ ] Rediger post og verifiser at endringer speiles i frontend.
- [ ] Slett post → forsvinner i liste og detalj.
- [ ] Test valideringsfeil (f.eks. manglende tittel).

### 1.5 Full systemtest (første pass)
- [ ] Gå gjennom full testplan (15-punkts planen vi laget).
- [ ] Loggfør eventuelle avvik i seksjonen «5. Logg over avvik / issues».

#### Done-kriterier fase 1
- Frontend → Backend → DB fungerer 100 %.
- Ingen mock i aktiv bruk.
- Admin kan opprette, redigere og slette poster.
- Kommentarer og reaksjoner fungerer og lagres i database.
- Testplan gjennomført uten åpne røde punkter.

---

## 2. FASE 2 — Layout-finpuss + forberede grupper + snarveier
**Mål:** Gi appen struktur som portal og klargjøre for kommende funksjonalitet.

### 2.1 Layout-forbedringer (UI/UX)
- [ ] Enhetlig typografi, spacing, card-design og knapper.
- [ ] Ryddig feed-layout (konsistente margins + bedre lesbarhet).
- [ ] Forbedre toppmeny / header.
- [ ] Forberede et område for snarveier (visuelt).
- [ ] Forberede et område / mekanisme for grupper (ikke full logikk ennå).

### 2.2 Grupper – design + minimumsmodell
- [ ] Definer *hva* grupper betyr i v1 (målgruppe? team? segment?).
- [ ] Lag enkel tabellmodell: `groups`, `post_groups`.
- [ ] Oppdater backend med støtte for filtrering (uten UI-kobling ennå).
- [ ] Legg inn enkel UI-representasjon av grupper (placeholder).

### 2.3 Snarveier – første versjon
- [ ] Definer type snarveier (globale? per bruker? per gruppe?).
- [ ] Hardkodet liste for testing i UI.
- [ ] Visuell plassering i layout.
- [ ] Forbered DB-struktur (kan implementeres senere).

#### Done-kriterier fase 2
- Layout er stabil og ryddig.
- Grupper har definert modell + lett backend-støtte.
- Snarveier vises i UI og er klare for videreutvikling.
- Ingen blokkere for å gå videre til GitHub/flytteplan.

---

## 3. FASE 3 — GitHub + flytteplan (Endre-verifisering)
**Mål:** Klargjøre repo og prosess før første staging-deploy til GCP.

### 3.1 Flytte repo til GitHub
- [ ] Opprett privat repo (Elkonor-org eller personlig).
- [ ] Koble lokalt repo til GitHub:
  - `git remote add origin <url>`
  - `git push -u origin master` eller `main`
- [ ] Avklar branch-strategi (anbefalt: `main` + `dev`).

### 3.2 Opprett dokument: `DEPLOY_PLAN_STAGING.md`
Bør inneholde:
- [ ] Krav til miljø (GCP-prosjekt, roller, tilgang).
- [ ] Cloud SQL-oppsett (Postgres).
- [ ] Dockerfile backend (multi-stage).
- [ ] Dockerfile / build-oppsett for frontend.
- [ ] Cloud Run-deploy-struktur.
- [ ] Environment-variabler for staging.
- [ ] URL-struktur (API + frontend).
- [ ] Test-sjekkliste Endre skal følge for å bekrefte OK.

### 3.3 Gjennomgang med Endre
- [ ] Presentere flytteplan.
- [ ] Notere tekniske og sikkerhetsrelaterte avklaringer.
- [ ] Oppdatere planen etter innspill.

#### Done-kriterier fase 3
- Repo på GitHub.
- Flytteplan skrevet og verifisert av Endre.
- Staging-arbeid kan starte uten åpne spørsmål.

---

## 4. FASE 4 — (placeholder) Staging i GCP
**Mål:** Gjennomføre første staging-deploy når fase 1–3 er fullført.  
**Ikke aktiv før Endre har signert flytteplanen.**

(Detaljer fylles inn i `DEPLOY_PLAN_STAGING.md`.)

---

## 5. Logg over avvik / issues funnet i testing
Bruk denne seksjonen fortløpende.

- 2025-..-.. – …
- 2025-..-.. – …

---

## 6. Notat om oppdatering av denne filen
Når oppgaver endres status, bruk f.eks.:
- `[x] Gjennomført`
- `[ ] Flyttet til neste fase`
- `⚠️ Avklart, men avventer ekstern avhengighet`
