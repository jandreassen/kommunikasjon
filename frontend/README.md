# Frontend – Nyheter & Kommunikasjon

Dette er frontend-delen av kommunikasjonsplattformen for Elkonor.

## 🛠️ Teknologi

- **SvelteKit** (Svelte 5 med runes)
- **TypeScript** (strict mode)
- **Tailwind CSS** + **DaisyUI**
- **@tailwindcss/typography** for rik tekst-formatering

## 📁 Mappestruktur

```
src/
├── routes/                      # SvelteKit routes
│   ├── +layout.svelte          # Hovedlayout
│   ├── +page.svelte            # Feed-side (startside)
│   ├── posts/
│   │   └── [id]/
│   │       └── +page.svelte    # Saksside (detaljvisning)
│   └── admin/
│       └── +page.svelte        # Admin-dashbord
├── lib/
│   ├── components/             # Svelte-komponenter
│   ├── types/                  # TypeScript type-definisjoner
│   │   ├── post.ts
│   │   ├── comment.ts
│   │   ├── reaction.ts
│   │   └── segment.ts
│   ├── api/
│   │   └── mock-data.ts        # Mock-data for utvikling
│   └── stores/
│       └── posts.ts            # State management med Svelte 5 runes
└── app.css                      # Tailwind CSS imports
```

## 🚀 Kjøre prosjektet

```bash
# Installer avhengigheter
npm install

# Start dev-server
npm run dev

# Bygg for produksjon
npm run build

# Preview production build
npm run preview
```

## 🎨 Design

Prosjektet bruker DaisyUI med et tilpasset "elkonor"-tema som matcher Elkonor sitt design-system.
Temaet er definert i `tailwind.config.js`.

## 📝 Neste steg

1. Implementere mock-data i `lib/api/mock-data.ts`
2. Lage komponenter for feed og saksvisning
3. Implementere state management med Svelte 5 runes
4. Lage admin-grensesnitt for å opprette saker
