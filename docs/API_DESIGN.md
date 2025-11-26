# API_DESIGN – Nyheter & Kommunikasjon

Dette dokumentet beskriver API-kontrakten for nyhets- og kommunikasjonsplattformen.
Målet er at frontend kan utvikles uavhengig av backend, og at backend senere kan
implementeres i Go som en del av `administrasjon`-API-et i Elkonor-monorepoet.

> Viktig: Dette er en *kontrakt*, ikke implementasjon. Endepunktene kan ligge
> under f.eks. `/api/news/...` i administrasjon-backenden.

## Frontend-konfigurasjon (mock vs. real backend)

Frontend kan kjøre i to modi:

- **Mock-modus (standard):** Når `PUBLIC_API_BASE_URL` er tom eller ikke satt i `frontend/.env`, bruker frontend mock-data fra `src/lib/api/mock-data.ts`. Dette gjør det mulig å utvikle og teste uten en kjørende backend.

- **Real backend:** Når `PUBLIC_API_BASE_URL=http://localhost:8080` (eller annen URL) er satt i `frontend/.env`, gjør frontend faktiske API-kall til Go-backend. Krever at backend kjører og at database er satt opp.

Se `frontend/.env.example` for konfigurasjon.

---

## 1. Overordnede prinsipper

- Alle kall forutsetter at brukeren er autentisert med JWT fra administrasjon-appen.
- Multi-tenant håndteres via eksisterende mekanisme i administrasjon (bedrift/tenant i token).
- Responsformat: JSON.
- Tidsstempler: ISO 8601 (UTC), f.eks. `2025-01-01T12:00:00Z`.
- Feilhåndtering: konsistent feilkropp (se eget punkt).

---

## 2. Domene-objekter

### 2.1 Segment

Segmenter definerer målgrupper for saker (nyheter/meldinger).

```ts
type SegmentType = 'all' | 'company' | 'role' | 'custom';

interface Segment {
  id: string;             // uuid
  type: SegmentType;      // 'all' | 'company' | 'role' | 'custom'
  companyId?: string;     // uuid, for company-spesifikke segmenter
  role?: string;          // f.eks. 'montør', 'prosjektleder', 'leder'
  name: string;           // visningsnavn, f.eks. "Alle montører i Bedrift X"
}
2.2 Post (sak/nyhet)
ts
Kopier kode
type PostPriority = 'normal' | 'important' | 'critical';

interface Post {
  id: string;             // uuid
  title: string;
  summary: string;        // kort ingress
  content: string;        // rik tekst (f.eks. markdown)
  category: string;       // 'HMS' | 'IT' | 'FAG' | 'DRIFT' | etc.
  authorId: string;       // uuid
  authorName?: string;    // valgfritt, for enkel visning
  createdAt: string;      // ISO timestamp
  updatedAt: string;      // ISO timestamp
  priority: PostPriority;
  segmentIds: string[];   // kobling mot Segment
  isPinned: boolean;      // om saken skal vises "sticky" øverst
}
2.3 Comment (kommentar)
ts
Kopier kode
interface Comment {
  id: string;             // uuid
  postId: string;         // uuid
  authorId: string;       // uuid
  authorName?: string;
  content: string;
  createdAt: string;      // ISO timestamp
}
2.4 Reaction (reaksjon)
ts
Kopier kode
type ReactionType = 'like' | 'love' | 'seen';

interface Reaction {
  id: string;             // uuid
  postId: string;         // uuid
  userId: string;         // uuid
  type: ReactionType;
  createdAt: string;      // ISO timestamp
}
2.5 ReadReceipt (leselogging)
ts
Kopier kode
interface ReadReceipt {
  id: string;             // uuid
  postId: string;         // uuid
  userId: string;         // uuid
  firstReadAt: string;    // første gang bruker åpnet saken
  lastReadAt: string;     // siste gang bruker åpnet saken
  readCount: number;      // hvor mange ganger bruker har lest
}
3. Endepunkter
Alle endepunkter antas å ligge under en base-path, f.eks. /api/news.

3.1 Feed og saker
GET /api/news/posts
Henter liste over saker filtrert for innlogget bruker.

Query-parametre (valgfri):

category: string

priority: normal | important | critical

search: string (søk i tittel + innhold)

page: number (default 1)

pageSize: number (default 20, max f.eks. 100)

segmentId: string (om man vil tvinge feed mot et spesifikt segment)

Respons:

ts
Kopier kode
interface PostListItem extends Post {
  totalReactions: number;
  totalComments: number;
  totalReads: number;
  hasUserRead?: boolean;
}

interface GetPostsResponse {
  items: PostListItem[];
  page: number;
  pageSize: number;
  totalItems: number;
  totalPages: number;
}
GET /api/news/posts/:id
Henter én spesifikk sak.

Respons:

ts
Kopier kode
interface GetPostResponse {
  post: Post;
  stats: {
    totalReactions: number;
    totalComments: number;
    totalReads: number;
    uniqueReaders: number;
  };
}
POST /api/news/posts
Oppretter ny sak.

Auth: krever at bruker har rolle som forfatter/redaktør.

Body:

ts
Kopier kode
interface CreatePostRequest {
  title: string;
  summary: string;
  content: string;
  category: string;
  priority: PostPriority;
  segmentIds: string[];
  isPinned?: boolean;
}
Respons:

ts
Kopier kode
interface CreatePostResponse {
  post: Post;
}
PATCH /api/news/posts/:id
Oppdaterer eksisterende sak.

Auth: forfatter eller redaktør/admin.

Body (alle felter valgfrie):

ts
Kopier kode
interface UpdatePostRequest {
  title?: string;
  summary?: string;
  content?: string;
  category?: string;
  priority?: PostPriority;
  segmentIds?: string[];
  isPinned?: boolean;
}
Respons:

ts
Kopier kode
interface UpdatePostResponse {
  post: Post;
}
DELETE /api/news/posts/:id
Sletter en sak.

Auth: redaktør/admin.

Respons:

ts
Kopier kode
interface DeletePostResponse {
  success: boolean;
}
3.2 Kommentarer
GET /api/news/posts/:id/comments
Henter alle kommentarer for en sak.

Respons:

ts
Kopier kode
interface GetCommentsResponse {
  items: Comment[];
}
POST /api/news/posts/:id/comments
Oppretter kommentar på en sak.

Body:

ts
Kopier kode
interface CreateCommentRequest {
  content: string;
}
Respons:

ts
Kopier kode
interface CreateCommentResponse {
  comment: Comment;
}
DELETE /api/news/comments/:commentId
Sletter en kommentar.

Auth: eier av kommentaren eller redaktør/admin.

Respons:

ts
Kopier kode
interface DeleteCommentResponse {
  success: boolean;
}
3.3 Reaksjoner
POST /api/news/posts/:id/reactions
Lagrer en reaksjon fra innlogget bruker.

Body:

ts
Kopier kode
interface AddReactionRequest {
  type: ReactionType;   // 'like' | 'love' | 'seen'
}
Respons:

ts
Kopier kode
interface AddReactionResponse {
  reaction: Reaction;
}
DELETE /api/news/reactions/:reactionId
Fjerner en reaksjon.

Respons:

ts
Kopier kode
interface DeleteReactionResponse {
  success: boolean;
}
(Alternativt, kan også ha DELETE /api/news/posts/:id/reactions?type=like hvis vi vil gjøre det mer REST-ish.)

3.4 Leselogging & statistikk
POST /api/news/posts/:id/read
Kalles fra frontend når en bruker faktisk åpner en sak (for å logge lesing).

Body: tom.

Respons:

ts
Kopier kode
interface MarkReadResponse {
  success: boolean;
}
GET /api/news/posts/:id/stats
Henter aggregert statistikk for én sak.

Respons:

ts
Kopier kode
interface GetPostStatsResponse {
  postId: string;
  totalReads: number;
  uniqueReaders: number;
  totalReactions: number;
  totalComments: number;
}
GET /api/news/stats/overview
Gir en enkel oversikt, f.eks. de mest leste sakene siste 30 dager.

Query-parametre (valgfri):

days: number (default 30)

Respons:

ts
Kopier kode
interface TopPostStats {
  postId: string;
  title: string;
  totalReads: number;
  uniqueReaders: number;
}

interface GetOverviewStatsResponse {
  from: string; // ISO timestamp
  to: string;   // ISO timestamp
  topPosts: TopPostStats[];
}
3.5 Segmenter (målgrupper)
På sikt vil segmentene sannsynligvis henge tett sammen med eksisterende
roller/bedrifter i administrasjonssystemet. I MVP kan vi støtte en enkel modell.

GET /api/news/segments
Henter segmenter som innlogget bruker har lov å bruke.

Respons:

ts
Kopier kode
interface GetSegmentsResponse {
  items: Segment[];
}
(Opprettelse/endring av segmenter kan ligge i senere fase eller håndteres sentralt.)

4. Feilhåndtering
Alle feil skal returnere en konsistent struktur:

ts
Kopier kode
interface ApiError {
  error: string;         // kort feilkode, f.eks. 'VALIDATION_ERROR'
  message: string;       // menneskelesbar tekst
  details?: any;         // valgfritt, kan brukes til valideringsdetaljer
}
HTTP-koder (forslag):

400 – valideringsfeil / ugyldig input

401 – ikke autentisert

403 – ikke tilgang

404 – ikke funnet (post, kommentar, etc.)

409 – konflikt (f.eks. duplikat reaksjon)

500 – uventet serverfeil

5. Videre utvidelser (ikke MVP, men nice to have)
Mulighet for å markere en sak som “obligatorisk å lese” og egen oversikt over
hvilke brukere/bedrifter som ikke har lest.

E-post-/Teams-varsler trigget av nye saker med priority = 'important'
eller priority = 'critical'.

AI-sammendrag av innhold (f.eks. eget felt summary_ai).

Disse skal ikke implementeres før MVP er på plass, men API-designet
er laget slik at det er enkelt å utvide.