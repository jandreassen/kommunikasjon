# Kravspesifikasjon – Nyheter & Kommunikasjon

Dette dokumentet beskriver funksjonelle og tekniske krav for MVP.

## 1. Mål

Lage en moderne, enkel og mobilvennlig plattform for internkommunikasjon for Elkonor og medlemsbedrifter.

## 2. Funksjonelle krav (MVP)

### 2.1 Feed
- Listevisning av nyheter/saker
- Filtrering på:
  - kategori
  - segmentmålgruppe
  - viktighet (normal / viktig / kritisk)
- Sortering: nyeste først

### 2.2 Saksside
- Full tekst
- Reaksjoner (like, love, etc.)
- Kommentarer
- Visning av:
  - kategori
  - forfatter
  - dato
  - målgrupper

### 2.3 Opprettelse av sak
- Tittel
- Ingress
- Innhold (rik tekst/markdown)
- Kategori
- Prioritet (normal/viktig/kritisk)
- Ett eller flere segmenter
- Publisering

### 2.4 Kommentarer
- Opprette kommentar
- Lese kommentarer

### 2.5 Reaksjoner
- Legge til/fjerne reaksjon
- Vise antall reaksjoner

### 2.6 Søk
- Søk i tittel og innhold

### 2.7 Enkel analyse
- Antall visninger
- Antall unike lesere

## 3. Ikke-funksjonelle krav
- Mobilvennlig UI
- Rask lastetid (SvelteKit + SSR)
- Tilgjengelighet (min. WCAG 2.1 AA)
- Enkelt å utvide med ny funksjonalitet senere

## 4. Teknologi (planlagt i monorepo)
- SvelteKit + TypeScript
- Tailwind + DaisyUI
- Go backend integrert i administrasjon-app
- PostgreSQL med RLS og audit logging
- JWT-basert autentisering
