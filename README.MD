# Kommunikasjon – Nyheter & Internmeldinger

Dette prosjektet er et selvstendig utviklingsmiljø for å bygge en intern plattform for nyheter, kommunikasjon og meldinger for Elkonor.

Målet er å utvikle løsningen her lokalt i mitt eget repo i samarbeid med Claude Code, og senere flytte det inn som en ny app i Elkonor monorepoet (`apps/nyheter` eller lignende).

## 🎯 Formål

Plattformen skal:
- gjøre det enkelt å publisere nyheter og meldinger
- støtte målgrupper og segmentering (bedrift, rolle, avdeling)
- gi kommentarer og reaksjoner
- kunne måle lesing og engasjement
- fungere som en lettvekts intern kommunikasjonstjeneste

## 📁 Struktur
kommunikasjon/
├── docs/
│ ├── BRUKERHISTORIER.md
│ ├── KRAVSPES.md
├── CLAUDE.md
└── README.md

## 🧱 Teknologi

Prosjektet utvikles i SvelteKit + TypeScript og skal senere bruke:

- Tailwind CSS + DaisyUI (som i Elkonor sitt design-system)
- Go backend (integreres i `administrasjon` API-et i monorepoet)
- PostgreSQL 18 + RLS (multi-tenant)
- JWT-baserte tokens fra administrasjon-appen

I starten lages kun frontend + API-design og dokumentasjon her.

## 📊 Status

Se [STATUS.md](./STATUS.md) for detaljert status på hva som er gjort og neste steg.

**Siste oppdatering:** Feed-side og detaljside er implementert med mock-data, men styling må fikses.

## 🚀 Kom i gang

```bash
cd frontend
npm install
npm run dev
```

Åpne http://localhost:5173/ (eller den porten som vises i terminalen)
