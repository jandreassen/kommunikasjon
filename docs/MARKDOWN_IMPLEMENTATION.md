# Markdown Editor Implementation

## Oversikt

Implementert Markdown-editor med Tiptap i admin-grensesnittet for oppretting og redigering av nyheter.

## Frontend

### Komponenter

**MarkdownEditor.svelte**
- Tiptap-basert WYSIWYG editor
- Toolbar: Bold, Italic, H1/H2/H3, Bullet list, Code block
- To-veis konvertering: Markdown ↔ HTML
- Reaktiv synkronisering ved bytte fra preview til editor

**MarkdownPreview.svelte**
- Bruker `marked` for markdown parsing
- `DOMPurify` for XSS-sanitering
- Konsistent styling med editor

**PostEditor.svelte (oppdatert)**
- Integrert MarkdownEditor i content-feltet
- Toggle mellom "Rediger" og "Forhåndsvis"
- Valideringslogikk oppdatert:
  - `validate()` - kun valider touched fields (live)
  - `validateAll()` - valider alle ved submit

### Avhengigheter

```bash
npm install @tiptap/core @tiptap/pm @tiptap/starter-kit @tiptap/extension-placeholder marked dompurify
npm install -D @types/marked @types/dompurify
```

## Backend

### Database-schema

**Migrasjon:** `003_add_markdown_support.sql`

```sql
ALTER TABLE news_posts
  ADD COLUMN content_markdown text,
  ADD COLUMN content_html text;
```

**Felter:**
- `content` - Legacy field (HTML)
- `content_markdown` - Ren markdown fra editor
- `content_html` - Renderet HTML (server-side)

### Go Backend

**Markdown Helper** (`markdown.go`)
```go
func RenderMarkdownToHTML(md string) string
```
- Bruker `github.com/gomarkdown/markdown`
- CommonExtensions + AutoHeadingIDs
- HrefTargetBlank for sikkerhet

**Repository** (`repository.go`)

CreatePost:
```go
if req.ContentMarkdown != nil && *req.ContentMarkdown != "" {
    contentMarkdown = req.ContentMarkdown
    html := RenderMarkdownToHTML(*req.ContentMarkdown)
    contentHTML = &html
    content = html // Bakoverkompatibilitet
}
```

UpdatePost:
```go
if req.ContentMarkdown != nil {
    html := RenderMarkdownToHTML(*req.ContentMarkdown)
    updates = append(updates, "content_markdown = $X")
    updates = append(updates, "content_html = $Y")
    updates = append(updates, "content = $Z") // Legacy
}
```

**Types** (`types.go`)
```go
type Post struct {
    ContentMarkdown *string `json:"contentMarkdown,omitempty"`
    ContentHTML     *string `json:"contentHtml,omitempty"`
    // ... andre felter
}
```

### Request/Response Flow

**Frontend → Backend (POST /api/news/posts)**
```json
{
  "title": "...",
  "summary": "...",
  "content": "...",
  "contentMarkdown": "# Heading\n\n**Bold text**",
  "category": "...",
  "segmentIds": [...],
  ...
}
```

**Backend Processing:**
1. Motta `contentMarkdown`
2. Rendre til HTML: `RenderMarkdownToHTML(markdown)`
3. Lagre:
   - `content_markdown = "# Heading..."`
   - `content_html = "<h1>Heading</h1><p><strong>Bold text</strong></p>"`
   - `content = content_html` (legacy)

**Backend → Frontend**
```json
{
  "id": "...",
  "content": "<h1>...",
  "contentMarkdown": "# Heading...",
  "contentHtml": "<h1>Heading</h1>...",
  ...
}
```

**Frontend Usage:**
- Editor: `contentMarkdown`
- Preview/Display: `contentHtml`

## Sikkerhet

### Frontend
- DOMPurify saniterer HTML før rendering
- Whitelist: `p, br, strong, em, h1-h6, ul, ol, li, code, pre, a, img`

### Backend
- Markdown renderes server-side (client kan ikke injisere HTML)
- HrefTargetBlank forhindrer tabnabbing
- CommonExtensions (safe subset)

## Known Issues

**Tiptap HTML ↔ Markdown konvertering**
- Enkel regex-basert konvertering
- Støtter: Headers, Bold, Italic, Lists, Code blocks
- Ikke støttet: Tabeller, nested formatting, links, images

**Partial implementation:**
- `createPost` kaller backend ✅
- `updatePost` bruker fortsatt mock ❌
- `deletePost` bruker fortsatt mock ❌

**Validering:**
- Knapp disables ikke lenger basert på touched+valid
- Kun disabled under lagring

## Testing

1. Start backend: `cd backend && go build -o server.exe cmd/api/main.go && ./server.exe`
2. Start frontend: `cd frontend && npm run dev`
3. Gå til: http://localhost:5174/admin/news
4. Test:
   - Opprett nyhet med markdown
   - Toggle preview
   - Verifiser i database:
     ```sql
     SELECT title, content_markdown, content_html FROM news_posts ORDER BY created_at DESC LIMIT 1;
     ```

## Neste Steg

- [ ] Implementer `updatePost` mot backend
- [ ] Implementer `deletePost` mot backend
- [ ] Bedre markdown-konvertering (bruk bibliotek)
- [ ] Støtte for bilder og lenker i editor
- [ ] Lagre markdown i editor ved re-editing
- [ ] Fiks frontend API-kall (POST går ikke gjennom)
