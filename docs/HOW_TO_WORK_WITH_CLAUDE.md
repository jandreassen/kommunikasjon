# HOW_TO_WORK_WITH_CLAUDE.md
Effektiv arbeidsflyt for utviklingsprosjekt med Claude i VS Code

Dette dokumentet beskriver hvordan du jobber effektivt med Claude i et reelt utviklingsprosjekt.  
Målet er:

- konsistent kvalitet  
- ingen korrupt kode  
- ingen tap av kontekst  
- forutsigbare resultater  
- Claude gjør det han skal – og ikke det han ikke skal  

Dette er en operativ manual, ikke teori.

---

# 1. Hovedprinsipp
Claude jobber **AKKURAT** slik du instruerer ham.

Han husker ikke:
- det som står i denne filen
- andre docs-filer
- tidligere samtaler  
med mindre du eksplisitt får ham til å lese dem på nytt.

Han er ikke “memory-basert”.  
Han er **kontekst-basert**.

For at Claude skal fungere optimalt må du:
- ha filene åpne i VS Code  
- bruke riktig prompt  
- holde konteksten ren  
- resync’e mellom faser  

---

# 2. Når du MÅ restarte Claude
Claude bruker en intern kontekstbuffer.  
Når VS Code viser:

- “Conversation compacted”  
- “Context shrinking”  
- kontekst % i gul/oransje/rød  

➡️ **Da MÅ du restarte Claude.**

Hvis ikke:
- glemmer han filer  
- mister logisk forståelse  
- finner på ting  
- gjør utilsiktede omskrivinger  

Restart er obligatorisk for sikker utvikling.

---

# 3. Standard Claude-workflow (bruk alltid denne)

## Steg 1 — Start en ny Claude-sesjon
Alltid en fresh start når du skal gjøre noe nytt.

## Steg 2 — Send resync-prompten
Denne oppdaterer Claudes forståelse av prosjektet:

Før vi går videre, resynkroniser prosjektet.

Les gjennom alle relevante filer i:

docs/

src/

API_DESIGN.md

BACKEND_DESIGN.md

CLAUDE.md

README.md

Ikke gjør endringer enda.

Oppsummer kort:

Frontend-status

Backend-status

Neste steg i utviklingsplanen

Bekreft når du er oppdatert.

shell
Kopier kode

Når han svarer med oppsummering → han er synkronisert.

## Steg 3 — Gi ham én konkret oppgave
Ikke gi to oppgaver samtidig.

Dårlig:
> “Fiks dette og lagre alt og lag ny struktur og redesign ting.”

Bra:
> “Implementer GET /api/news/posts.  
> Bruk BACKEND_DESIGN.md.  
> Ikke rør frontend.”

## Steg 4 — Når Claude er ferdig → commit

git add .
git commit -m "Kort og tydelig beskrivelse"

yaml
Kopier kode

Commit ALLTID før neste Claude-sesjon.

## Steg 5 — Start på nytt
Restart + resync mellom alle større steg.

---

# 4. Hva Claude IKKE skal gjøre
Claude skal aldri:

- endre filer du ikke nevner  
- lage nye moduler uten godkjenning  
- ta snarveier rundt API_DESIGN  
- endre dokumentasjon uten at du ber om det  
- skrive over hele filer “for å rydde”  
- mikse UI/design og backend samtidig  

Hvis han gjør det → restart + resync.

---

# 5. Dokumentasjonen er alltid master-kilde
Før Claude gjør kodeendringer:

1. Oppdater docs (API_DESIGN.md, BACKEND_DESIGN.md, KRAVSPES.md)  
2. Commit  
3. Restart Claude  
4. Resync  
5. La han implementere

Claude skal alltid følge dokumentasjonen – aldri finne på egne mønstre.

---

# 6. Jobb i små, kontrollerte steg
Store oppgaver skal brytes opp.

Eksempel backend:

1. GET /posts  
2. GET /posts/:id  
3. POST /comments  
4. POST /reactions  
5. read-receipts  
6. admin endpoints  

Én Claude-sesjon per steg.  
Én commit per steg.

---

# 7. Hvordan unngå korrupt kode
Følg disse reglene:

- Gi alltid klare grenser (“rør kun disse filene”)  
- Les diff før commit  
- Commit ofte  
- Restart ved compacting  
- Ikke la Claude “forbedre” ting du ikke ba om  

---

# 8. Hvordan stoppe AI-kaos
Hvis Claude begynner å:

- endre for mye  
- skrive over alt  
- misforstå oppgaven  
- gjøre ting du ikke ba om  

→ Avbryt  
→ Restart Claude  
→ Resync  
→ Gi oppgaven på nytt

---

# 9. Filer Claude ALLTID må lese først
- `API_DESIGN.md`  
- `BACKEND_DESIGN.md`  
- `CLAUDE.md`  
- `KRAVSPES.md`  
- `BRUKERHISTORIER.md`  
- relevante src/-filer  

Dette gir forutsigbarhet.

---

# 10. Oppsummering – slik jobber du effektivt med Claude

1. Restart  
2. Resync  
3. Avgrenset oppgave  
4. Endring  
5. Commit  
6. Restart  
7. Resync  
8. Neste steg  

Følger du dette → Claude oppfører seg som en **superrask, stabil senior fullstackutvikler.**

---