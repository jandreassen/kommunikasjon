# BACKEND_DESIGN – Nyheter & Kommunikasjon

Dette dokumentet beskriver hvordan backend for nyhets- og kommunikasjonsplattformen skal bygges,
basert på API-kontrakten i `API_DESIGN.md` og de tekniske rammene i Elkonor/Imaker sin stack.

Målet er at en Go-utvikler skal kunne implementere backend uten ekstra muntlig forklaring.

---

## 1. Kontekst og rammer

- Backend implementeres i **Go** som en del av eksisterende `administrasjon`-API.
- **Autentisering og multi-tenant**:
  - Gjenbruk eksisterende autentiseringsløsning (JWT)
  - Bedrifts-/tenant-id leses fra token (samme som annen admin-funksjonalitet)
  - All data i nyhetsmodulen er knyttet til en tenant/bedrift via `company_id`.
- **Database**:
  - PostgreSQL 15/16+ (samme som resten)
  - RLS (Row Level Security) brukes for å sikre at en tenant kun ser egne data.
- **API-format**:
  - JSON
  - Feilformat følger `ApiError` som definert i `API_DESIGN.md`.

All logikk skal være enkel, eksplisitt og etterprøvbar.

---

## 2. Datamodell (PostgreSQL)

Tabellnavn og felter er valgt for å matche API-modellene, men med klassisk snake_case.

### 2.1 `news_posts`

Nyhets- og meldingssaker.

```sql
CREATE TABLE news_posts (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id      uuid NOT NULL,                 -- tenant
    title           text NOT NULL,
    summary         text NOT NULL,
    content         text NOT NULL,
    category        text NOT NULL,                 -- f.eks. 'HMS', 'IT', 'DRIFT'
    priority        text NOT NULL,                 -- 'normal' | 'important' | 'critical'
    is_pinned       boolean NOT NULL DEFAULT false,
    author_id       uuid NOT NULL,                 -- refererer til bruker-id i eksisterende system
    author_name     text,                          -- lagres for å unngå join ved visning
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);
Indekser (forslag):

sql
Kopier kode
CREATE INDEX idx_news_posts_company_created
    ON news_posts (company_id, created_at DESC);

CREATE INDEX idx_news_posts_company_category
    ON news_posts (company_id, category);

CREATE INDEX idx_news_posts_company_priority
    ON news_posts (company_id, priority);
2.2 news_segments
Segmenter/målgrupper. I første versjon kan segmenter konfigureres sentralt (f.eks. “Alle”, “Alle montører”).

sql
Kopier kode
CREATE TABLE news_segments (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id      uuid NOT NULL,          -- tenant (kan være "Elkonor" eller medlemsbedrift)
    type            text NOT NULL,          -- 'all' | 'company' | 'role' | 'custom'
    role            text,                   -- f.eks. 'montør', 'prosjektleder'
    name            text NOT NULL           -- visningsnavn
    -- ev. senere: metadata for kobling mot AD/roller
);
Indeks:

sql
Kopier kode
CREATE INDEX idx_news_segments_company
    ON news_segments (company_id);
2.3 news_post_segments
Koblingstabell mellom news_posts og news_segments.

sql
Kopier kode
CREATE TABLE news_post_segments (
    post_id         uuid NOT NULL REFERENCES news_posts(id) ON DELETE CASCADE,
    segment_id      uuid NOT NULL REFERENCES news_segments(id) ON DELETE CASCADE,
    PRIMARY KEY (post_id, segment_id)
);
2.4 news_comments
Kommentarer til saker.

sql
Kopier kode
CREATE TABLE news_comments (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id         uuid NOT NULL REFERENCES news_posts(id) ON DELETE CASCADE,
    company_id      uuid NOT NULL,              -- tenant, speiler postens company_id
    author_id       uuid NOT NULL,
    author_name     text,
    content         text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_news_comments_post_created
    ON news_comments (post_id, created_at);
2.5 news_reactions
Reaksjoner (like/love/seen).

sql
Kopier kode
CREATE TABLE news_reactions (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id         uuid NOT NULL REFERENCES news_posts(id) ON DELETE CASCADE,
    company_id      uuid NOT NULL,
    user_id         uuid NOT NULL,
    type            text NOT NULL,              -- 'like' | 'love' | 'seen'
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX uix_news_reactions_post_user_type
    ON news_reactions (post_id, user_id, type);
2.6 news_read_receipts
Tracking av lesing av saker.

sql
Kopier kode
CREATE TABLE news_read_receipts (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id         uuid NOT NULL REFERENCES news_posts(id) ON DELETE CASCADE,
    company_id      uuid NOT NULL,
    user_id         uuid NOT NULL,
    first_read_at   timestamptz NOT NULL DEFAULT now(),
    last_read_at    timestamptz NOT NULL DEFAULT now(),
    read_count      integer NOT NULL DEFAULT 1
);

CREATE UNIQUE INDEX uix_news_read_receipts_post_user
    ON news_read_receipts (post_id, user_id);
3. RLS og tilgangsstyring
Alle tabeller i nyhetsmodulen skal sikres med RLS per company_id.

Eksempel for news_posts:

sql
Kopier kode
ALTER TABLE news_posts ENABLE ROW LEVEL SECURITY;

CREATE POLICY news_posts_tenant_isolation ON news_posts
    USING (company_id = current_setting('app.current_company_id')::uuid);
Tilsvarende policy settes for:

news_comments

news_reactions

news_read_receipts

news_segments

news_post_segments (policy basert på join til posts/segments eller egen company_id-kolonne)

Viktig:
app.current_company_id må settes i Go-koden per request basert på token, slik det gjøres i resten av administrasjonssystemet.

4. API-endepunkter (mapping til datamodell)
API-kontrakten er definert i API_DESIGN.md. Her beskrives hvordan den faktisk henter data.

4.1 GET /api/news/posts
Henter liste med PostListItem.

Input:

Bruker hentet fra JWT (user_id, company_id, roller)

Query-parametre: category, priority, search, page, pageSize

Query-logikk (forenklet):

Start med news_posts filtrert på company_id = tenant.

Legg på filtrering på kategori/prioritet hvis satt.

Fulltekstsøk:

for enkelhet første versjon: WHERE title ILIKE '%term%' OR summary ILIKE '%term%' OR content ILIKE '%term%'

Beregn paging (offset/limit).

Aggregert metadata per post:

total_comments: COUNT(*) fra news_comments pr post

total_reactions: COUNT(*) fra news_reactions pr post

total_reads: COALESCE(SUM(read_count), 0) fra news_read_receipts pr post

Dette kan hentes med:

én query med LEFT JOIN LATERAL / subselects

eller flere queries (første versjon kan være flere, for enkelhet, så lenge tidsbruk er ok)

Respons:

Mapper til GetPostsResponse i API_DESIGN.md.

4.2 GET /api/news/posts/:id
Henter én sak.

Steg:

Sjekk at news_posts.id finnes og matcher company_id.

Hent saken.

Hent aggregert statistikk:

totalReactions, totalComments, totalReads, uniqueReaders.

Returner som GetPostResponse.

Ved ikke funnet → returner 404 med ApiError:

json
Kopier kode
{
  "error": "NOT_FOUND",
  "message": "Post not found"
}
4.3 POST /api/news/posts
Oppretter ny sak.

Validering:

title, summary, content, category, priority og minst ett segmentId må være satt.

priority må være én av normal|important|critical.

segmentIds må tilhøre samme company_id (eller globalt hvis Elkonor-nivå).

Handling:

Opprett rad i news_posts med:

company_id fra token

author_id fra token

author_name kan slås opp én gang mot brukertabellen eller hentes fra token hvis den finnes der.

Opprett rader i news_post_segments for hvert segment.

4.4 PATCH /api/news/posts/:id
Oppdaterer sak.

Hent posten, sjekk company_id og at bruker har rettigheter (forfatter eller rolle med “nyhetsredaktør”).

Oppdater bare felter som er sendt inn.

Ved oppdatering av segmentIds: slett eksisterende news_post_segments for posten, opprett nye.

4.5 DELETE /api/news/posts/:id
Soft delete eller hard delete – beslutning:

Første versjon: hard delete med ON DELETE CASCADE på relaterte tabeller.

Senere kan man legge til deleted_at for soft delete.

4.6 Kommentarer
GET /api/news/posts/:id/comments
Henter alle kommentarer for en post (tenant og post-id sjekkes).

Sortert stigende på created_at.

POST /api/news/posts/:id/comments
Krever autentisert bruker.

Validering: content ikke tomt.

Opprett rad i news_comments med:

company_id fra token

author_id + author_name.

4.7 Reaksjoner
POST /api/news/posts/:id/reactions
Bruker-id og type fra request.

Sjekk om det allerede finnes en rad for (post_id, user_id, type):

Hvis ikke → opprett.

Hvis ja → kan enten:

returnere eksisterende (idempotent), eller

returnere 409 CONFLICT (anbefales ikke i første versjon).

DELETE /api/news/reactions/:reactionId
Sjekk at reaksjon tilhører company_id og user_id (eller admin).

Slett raden.

4.8 Leselogging
POST /api/news/posts/:id/read
Ved kall:

Hvis ingen rad i news_read_receipts for (post_id, user_id):

opprett ny med first_read_at = now(), last_read_at = now(), read_count = 1

Hvis eksisterende rad:

oppdater last_read_at = now(), read_count = read_count + 1.

Respons:

json
Kopier kode
{ "success": true }
4.9 Oversiktsstatistikk
GET /api/news/stats/overview?days=30
days default = 30.

Beregner from = now() - interval 'X days'.

Henter topp X poster (f.eks. 10) etter uniqueReaders eller totalReads fra news_read_receipts.

Returneres som GetOverviewStatsResponse.

5. Feilhåndtering
Alle feil skal returneres som:

json
Kopier kode
{
  "error": "ERROR_CODE",
  "message": "Menneskelesbar forklaring",
  "details": { "...": "valgfritt" }
}
Eksempler:

Valideringsfeil → 400 + error: "VALIDATION_ERROR".

Ikke autentisert → 401 + error: "UNAUTHORIZED".

Ikke tilgang (feil company/rolle) → 403 + error: "FORBIDDEN".

Ikke funnet → 404 + error: "NOT_FOUND".

DB/andre tekniske feil → 500 + error: "INTERNAL_ERROR".

6. Migrasjoner og seed-data
Alle tabeller opprettes via eksisterende migrasjonssystem (samme som andre moduler).

Seed-data for utvikling:

3–5 news_posts

noen news_segments

tilhørende news_post_segments

et par news_comments og news_reactions

Seed skal tydelig merkes som “dev only”.

7. Videre utvidelser (ikke MVP, men planlagt)
Grupper:

Egne tabeller for grupper og medlemskap

Grupper representeres som type = 'custom' i news_segments

Post → segment-kobling gjenbrukes.

Obligatorisk lesing:

nytt felt på news_posts (f.eks. requires_acknowledgement boolean)

egen tabell for eksplisitt bekreftelse.

Varsling:

Triggere eller bakgrunnsjobber når nye important/critical-poster opprettes.

Arkivering/levetid:

felt expires_at for automatisk skjuling i feed.

Disse skal ikke implementeres før grunnfunksjonaliteten (GET/POST posts, comments, reactions, read receipts) er på plass.

---

## 8. Implementasjonsstatus

**Sist oppdatert:** 2025-11-26

### ✅ Implementert

- **Database-struktur:**
  - Alle tabeller opprettet (news_posts, news_segments, news_post_segments, news_comments, news_reactions, news_read_receipts)
  - Indexes og RLS-policies er på plass
  - Seed-data for utviklingstesting

- **Backend-arkitektur:**
  - Go-prosjekt med Chi router v5
  - Repository pattern for datahåndtering
  - RLS middleware for multi-tenant isolasjon
  - Database connection management

- **Endepunkter:**
  - `GET /api/news/posts` – Henter liste over posts med filtrering (category, priority, search), paginering, og aggregert metadata (kommentarer, reaksjoner, lesinger)
  - `GET /api/news/posts/{id}` – Henter enkeltpost med stats
    - **Respons:** `{ post: Post, stats: { totalReactions, totalComments, totalReads, uniqueReaders } }`
    - **Validering:** UUID-format sjekkes, returnerer 400 ved ugyldig ID
    - **Error handling:** 404 ved ikke funnet, 500 ved serverfeil
    - **RLS:** Automatisk filtrering på company_id via middleware
    - **Stats:** Aggregert i én query med LEFT JOINs (comments, reactions, read receipts)

### 🔄 Registrert (placeholder, returnerer 501 Not Implemented)

- `POST /api/news/posts` – Opprett post
- `PATCH /api/news/posts/{id}` – Oppdater post
- `DELETE /api/news/posts/{id}` – Slett post
- `GET /api/news/posts/{id}/comments` – List kommentarer
- `POST /api/news/posts/{id}/comments` – Opprett kommentar
- `DELETE /api/news/comments/{commentId}` – Slett kommentar
- `POST /api/news/posts/{id}/reactions` – Legg til reaksjon
- `DELETE /api/news/reactions/{reactionId}` – Fjern reaksjon
- `POST /api/news/posts/{id}/read` – Marker som lest
- `GET /api/news/posts/{id}/stats` – Hent post-statistikk (note: stats er nå inkludert i GET /posts/{id})
- `GET /api/news/stats/overview` – Oversiktsstatistikk
- `GET /api/news/segments` – List segmenter

### 📝 Neste steg

1. ~~Implementere `GET /api/news/posts/{id}` med aggregert statistikk~~ ✅ Ferdig
2. Implementere POST/PATCH/DELETE for posts (krever autentisering og rollesjekk)
3. Implementere kommentarer
4. Implementere reaksjoner
5. Implementere read receipts
6. Implementere statistikkendepunkter
7. Implementere segmenthåndtering
8. Integrere JWT-autentisering (erstatte X-Company-ID header)

### 🔧 Teknisk stack

- **Språk:** Go 1.21+
- **Router:** Chi v5
- **Database:** PostgreSQL 15+ med RLS
- **Driver:** lib/pq
- **Arkitektur:** Repository pattern, clean separation of concerns