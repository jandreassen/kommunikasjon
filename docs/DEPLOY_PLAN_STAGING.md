# DEPLOY_PLAN_STAGING.md

# Deploy-plan for Kommunikasjon – Staging (GCP)

Formål: Beskrive nøyaktig hvordan backend, frontend og database skal deployes til Google Cloud i et stabilt staging-miljø.  
Planen skal godkjennes av Endre før gjennomføring.

---

## 1. Målbilde for staging

### 1.1 Infrastrukturkomponenter

- Backend: Go-app kjørende på Cloud Run (container)
- Frontend: Bygget Vite-app hostet enten på:
  - Cloud Run (egen container), eller
  - Cloud Storage + Cloud CDN (statisk hosting)
- Database: Cloud SQL for PostgreSQL (f.eks. versjon 15.x)
- Docker Registry: Artifact Registry (GCP)
- Networking:
  - Cloud Run → Cloud SQL via Cloud SQL Connector
  - Tjenester så langt mulig private og styrt via IAM

---

## 2. Forberedelser før deploy

### 2.1 Tilganger / roller (må avklares av Endre)

Følgende roller (eller tilsvarende) bør være tilgjengelig:

- Cloud Run Admin
- Cloud SQL Admin
- Artifact Registry Administrator
- Secret Manager Admin
- Service Account Admin
- Project IAM Admin (for å kunne sette riktige bindings)

### 2.2 GCP-prosjekt

- Prosjekt: `elkonor-kommunikasjon` (forslag – avklares)
- Region: `europe-north1` (Helsinki) eller `europe-west1` (Belgia)
- Staging-miljø: f.eks. prefiks/suffix `-staging` på tjenester og ressurser

---

## 3. Database – Cloud SQL for PostgreSQL

### 3.1 Opprett instans

- Type: PostgreSQL 15
- Maskinstørrelse: `db-f1-micro` (holder i staging)
- Storage: 10–20 GB
- Automatic backups: på
- High availability: av (staging)

### 3.2 Opprett database og bruker

- Database-navn: `kommunikasjon`
- Bruker: `app_user`
- Passord lagres i Secret Manager

Eksempel på connection string (logisk, ikke faktisk passord):

```text
postgres://app_user:<passord>@/kommunikasjon?host=/cloudsql/<project>:<region>:<instance>
```

### 3.3 Migrering av skjema og seed

Første staging-deploy:

- Velg enkel, manuell migrering for full kontroll.
- Alternativer:
  1. Kjør migreringsskript via `psql` fra Cloud Shell.
  2. Kjør Go-migreringsbinary (dersom laget) fra Cloud Shell.

Minst én verifisering:

- At tabeller matcher lokal migrasjon.
- At seed-data (dersom brukt) er lagt inn.

---

## 4. Docker – backend

### 4.1 Dockerfile (forslag)

```dockerfile
# Stage 1: Builder
FROM golang:1.22 AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

# Stage 2: Runtime
FROM gcr.io/distroless/base-debian12
WORKDIR /app

COPY --from=builder /app/server .

EXPOSE 8080
CMD ["./server"]
```

### 4.2 Bygg og push til Artifact Registry

Eksempel (region og prosjekt må tilpasses):

```bash
gcloud auth configure-docker europe-north1-docker.pkg.dev

docker build -t europe-north1-docker.pkg.dev/<project>/kommunikasjon/backend:staging .
docker push europe-north1-docker.pkg.dev/<project>/kommunikasjon/backend:staging
```

---

## 5. Docker – frontend

### 5.1 Build av frontend

Fra frontend-mappen:

```bash
npm ci
npm run build
```

Bygget output ligger i `dist/`.

### 5.2 Alternativ A – serve med Nginx (enkel løsning for staging)

```dockerfile
FROM nginx:stable-alpine
COPY dist /usr/share/nginx/html
EXPOSE 8080
```

Frontend container bygges og pushes tilsvarende backend:

```bash
docker build -t europe-north1-docker.pkg.dev/<project>/kommunikasjon/frontend:staging .
docker push europe-north1-docker.pkg.dev/<project>/kommunikasjon/frontend:staging
```

### 5.3 Alternativ B – statisk hosting (senere)

- Host `dist/` i en GCS-bucket
- Sett opp Cloud CDN
- Krever litt ekstra konfig, men er enklere på sikt

For første staging er Nginx + Cloud Run tilstrekkelig.

---

## 6. Cloud Run – backend

### 6.1 Opprett Cloud Run-service for backend

Eksempelkommando:

```bash
gcloud run deploy kommunikasjons-backend-staging   --image=europe-north1-docker.pkg.dev/<project>/kommunikasjon/backend:staging   --region=europe-north1   --platform=managed   --allow-unauthenticated=false   --set-env-vars=PORT=8080,ENV=staging   --set-secrets=DATABASE_URL=projects/<project>/secrets/staging_database_url:latest   --add-cloudsql-instances=<project>:europe-north1:kommunikasjon-sql
```

### 6.2 Environment-variabler i backend

Minimum:

- `PORT=8080`
- `ENV=staging`
- `DATABASE_URL` hentes fra Secret Manager og skal peke mot Cloud SQL-instansen via Cloud SQL Connector.

---

## 7. Cloud Run – frontend

### 7.1 Opprett Cloud Run-service for frontend

Eksempel:

```bash
gcloud run deploy kommunikasjons-frontend-staging   --image=europe-north1-docker.pkg.dev/<project>/kommunikasjon/frontend:staging   --region=europe-north1   --platform=managed   --allow-unauthenticated=true   --set-env-vars=PUBLIC_API_URL=https://kommunikasjon-api-staging.elkonor.no
```

Frontend må være konfigurert slik at den leser `PUBLIC_API_URL` (eller tilsvarende) for å vite hvor backend befinner seg.

---

## 8. DNS og URL-struktur

### 8.1 Foreslått URL-struktur for staging

Frontend:

```text
https://kommunikasjon-staging.elkonor.no
```

Backend (API):

```text
https://kommunikasjon-api-staging.elkonor.no
```

### 8.2 Oppsett (høynivå)

- Opprett DNS-oppføringer hos domeneregistrar / DNS-leverandør (f.eks. CNAME mot Google Load Balancer)
- Sett opp HTTP(S) Load Balancer for Cloud Run-tjenestene
- Bruk Google-managed TLS-sertifikater for HTTPS

Detaljert nettverksoppsett avklares og dokumenteres separat hvis nødvendig.

---

## 9. Testplan for staging (for Endre/verifisering)

### 9.1 Infrastruktur

- [ ] Cloud Run backend-service kjører uten feil (sjekk logs).
- [ ] Cloud SQL instans er opprettet, tilgjengelig og har korrekt skjema.
- [ ] Secret Manager inneholder `staging_database_url` og leses korrekt av Cloud Run.
- [ ] Cloud Run har Cloud SQL-tilkobling via connector.

### 9.2 Funksjonelle tester via staging-URL

- [ ] `GET /api/news/posts` (via staging URL) → 200 OK + liste med nyheter.
- [ ] `GET /api/news/posts/{id}` → 200 OK + detaljer + stats.
- [ ] Admin-innlogging (dersom tilgjengelig i staging), og:
  - Opprette ny post
  - Redigere eksisterende post
  - Slette post
- [ ] Legge inn kommentar på en post → vises i UI.
- [ ] Legge inn reaksjon → stats oppdatert.
- [ ] Frontend åpnet via `https://kommunikasjon-staging.elkonor.no` henter data fra `kommunikasjon-api-staging` (sjekk nettverksfanen i DevTools).

### 9.3 Sikkerhet og isolasjon

- [ ] Backend er ikke eksponert åpent hvis det ikke er ønsket (kan kreve autentisering via IAM / IAP).
- [ ] Staging og produksjon deler ikke database.
- [ ] Ingen sensitive prod-data brukt i staging.

---

## 10. Rollback-plan

Hvis staging-deploy skaper problemer:

1. Rull tilbake Cloud Run-service til forrige revisjon:

   ```bash
   gcloud run services update-traffic kommunikasjons-backend-staging      --to-revisions=<forrige-revisjon>=100
   ```

2. Hvis nye migreringer mot DB har skapt problemer:
   - Bruk snapshot / backup for å rulle tilbake (kun hvis nødvendig).
   - Alternativt kjør manuell “down”-migrering hvis dere har migreringssystem som støtter det.

3. Verifiser at gammel revisjon fungerer igjen via staging-URL.

---

## 11. Done-kriterier for første staging

- Staging-miljø oppe i GCP (backend + frontend + database).
- DNS peker til riktig staging-domener med gyldig HTTPS.
- Testene i kapittel 9 er gjennomført uten alvorlige feil.
- Endre har eksplisitt godkjent staging-oppsettet.
- Plan for overgang til produksjon kan lages med utgangspunkt i denne filen (egen PROD-plan).

---

## 12. Videre arbeid (etter godkjent staging)

- Opprette `staging`-branch i GitHub.
- Eventuelt sette opp enkel CI/CD (Cloud Build) for staging:
  - Build og push Docker-images ved merge til `staging`.
  - Automatisk redeploy til Cloud Run.
- Lage egen `DEPLOY_PLAN_PROD.md` basert på erfaringer fra staging.
