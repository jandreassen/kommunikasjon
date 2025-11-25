# Status - Kommunikasjonsapp

**Sist oppdatert:** 25. november 2025

## ✅ Hva som er gjort

### Prosjektoppsett
- SvelteKit-prosjekt opprettet i `frontend/`
- Tailwind CSS v3.4 installert og konfigurert
- DaisyUI installert for UI-komponenter
- TypeScript konfigurert

### Filstruktur
```
frontend/
├── src/
│   ├── lib/
│   │   ├── api/
│   │   │   └── mock-data.ts        ✅ Mock-data med 4 eksempelposter
│   │   ├── components/
│   │   │   └── PostCard.svelte     ✅ Komponent for å vise post-kort
│   │   ├── types/
│   │   │   ├── post.ts             ✅ Post-typer (Post, PostListItem, etc.)
│   │   │   ├── comment.ts          📝 Placeholder
│   │   │   ├── reaction.ts         📝 Placeholder
│   │   │   ├── segment.ts          📝 Placeholder
│   │   │   └── index.ts            ✅ Type-eksport
│   │   └── stores/
│   │       └── posts.ts            📝 Placeholder (tom)
│   └── routes/
│       ├── +layout.svelte          ✅ Layout med CSS-import
│       ├── +page.svelte            ✅ Feed-side med liste over poster
│       ├── admin/
│       │   └── +page.svelte        📝 Placeholder
│       └── posts/[id]/
│           ├── +page.svelte        ✅ Detaljside for enkeltpost
│           └── +page.ts            ✅ Laster postId fra URL
```

### Funksjonalitet
- **Feed-side (/)**: Viser liste over nyheter/saker med mock-data
- **Detaljside (/posts/[id])**: Viser full post med metadata og reaksjonsknapper
- **Mock-data**: 4 eksempelposter med kategorier (HMS, IT, Sosialt, Drift) og ulike prioriteter
- **PostCard-komponent**: Viser post med badges, metadata, og statistikk

## ⚠️ Kjente problemer

### Styling ser ikke bra ut
- Tailwind CSS og DaisyUI er installert, men styling rendrer ikke riktig
- Komponenter vises uten riktig formatering
- **Må undersøkes og fikses i neste sesjon**

### Teknisk gjeld
- Flere dev-servere kjører samtidig på forskjellige porter (5173-5178)
- Må ryddes opp

## 📋 Neste steg (prioritert)

### 1. Fikse styling (KRITISK)
- [ ] Undersøk hvorfor Tailwind/DaisyUI ikke rendrer riktig
- [ ] Verifiser at Tailwind config er korrekt
- [ ] Sjekk at DaisyUI-tema er aktivt
- [ ] Test at alle komponenter viser riktig styling

### 2. Ferdigstille grunnleggende visning
- [ ] Få feed-siden til å se profesjonell ut
- [ ] Få detaljsiden til å se profesjonell ut
- [ ] Legge til navigasjon/header

### 3. Implementere filtrering (når styling er OK)
- [ ] Fungerende kategori-filter på feed-siden
- [ ] Søkefunksjonalitet
- [ ] Sortering (dato, prioritet, ulest)

### 4. Implementere state management
- [ ] Lage fungerende store i `posts.ts` med Svelte 5 runes
- [ ] Håndtere ulest/lest status
- [ ] Håndtere reaksjoner

### 5. Kommentarfunksjonalitet
- [ ] Lage comment-typer og mock-data
- [ ] Komponent for å vise kommentarer
- [ ] Komponent for å legge til kommentar

### 6. Admin-dashbord
- [ ] Side for å opprette nye poster
- [ ] Side for å redigere eksisterende poster
- [ ] Segmentering (hvem skal se hva)

## 🔧 Teknisk info

**Dev-server kjører på:** http://localhost:5178/

**Viktige kommandoer:**
```bash
cd frontend
npm run dev          # Start dev-server
npm run build        # Bygg for produksjon
npm run check        # TypeScript type-sjekk
```

## 📝 Notater

- Prosjektet bruker Svelte 5 runes (`$state`, `$derived`, `$effect`)
- Tailwind v4 var ikke kompatibel med DaisyUI, derfor brukes v3.4
- Backend skal ikke implementeres her, kun frontend og API-kontrakt
- Skal senere flyttes inn i Elkonor monorepo under `apps/nyheter`
