# TODO – Admin & Editor Improvements

**Context:** This is the clean `master` branch after removing Svelte 5 hydration experiments. The backend markdown infrastructure is solid. The frontend currently uses a simple textarea for Markdown input.

---

## High Priority

### 1. Replace Simple Textarea with Svelte 5-Compatible Rich Text Editor

**Current State:**
- ✅ PostEditor uses simple `<textarea>` for Markdown input
- ✅ Backend accepts and stores markdown correctly
- ❌ No WYSIWYG / preview capability

**Problem with Tiptap:**
- Tiptap caused Svelte 5 hydration mismatches
- Complex to integrate with Svelte 5 runes (`$state`, `$derived`)
- Required SSR=false hacks to avoid errors

**Options to Evaluate:**

**A) Simple Markdown Editor with Live Preview (Recommended)**
- Use textarea + live preview pane side-by-side
- Libraries to consider:
  - `marked` (already in project) for Markdown→HTML
  - `DOMPurify` (already in project) for sanitization
  - Simple toolbar with buttons that insert Markdown syntax
- **Pros:**
  - Svelte 5 friendly (no external state management)
  - Lightweight
  - Full control over implementation
- **Cons:**
  - Not true WYSIWYG
  - Users see Markdown syntax

**B) Lexical (by Meta)**
- Modern, framework-agnostic rich text editor
- Better Svelte integration than Tiptap
- **Pros:** Modern architecture, actively maintained
- **Cons:** Large bundle size, learning curve

**C) ProseMirror (Tiptap's foundation)**
- Lower-level than Tiptap, more control
- **Pros:** Powerful, flexible
- **Cons:** Complex API, may have same hydration issues

**D) Milkdown**
- WYSIWYG Markdown editor built on ProseMirror
- **Pros:** Clean API, Markdown-first
- **Cons:** Less mature ecosystem

**Next Steps:**
- [ ] Evaluate Option A (simple markdown + preview) first
- [ ] If rich text is required, prototype Lexical in a test branch
- [ ] Ensure any solution works with SSR enabled (no global `ssr = false`)

---

### 2. Re-enable and Fix Stores in PostCard and PostDetail

**Current State:**
- ✅ Stores exist (`readStore.ts`, `reactionsStore.ts`)
- ❌ Disabled in PostCard.svelte and PostDetail.svelte to avoid hydration errors

**What Was Disabled:**
```typescript
// BEFORE (working, but disabled due to hydration):
const hasRead = $derived($readStore[post.id] === true);
const userReactions = $derived($reactionsStore[post.id] || []);

// CURRENT (hardcoded to avoid hydration):
const hasRead = false;
const userReactions: any[] = [];
```

**Root Cause:**
- Stores initialized on server with empty state
- Client initializes from localStorage
- Mismatch causes hydration errors in Svelte 5

**Solutions to Try:**

**Option 1: Client-Only Store Initialization**
```typescript
// Only read from localStorage on client
if (browser) {
  const stored = localStorage.getItem('readPosts');
  if (stored) readStore.set(JSON.parse(stored));
}
```

**Option 2: Use `onMount` for Store Subscriptions**
```typescript
let hasRead = $state(false);

onMount(() => {
  hasRead = $readStore[post.id] === true;
});
```

**Option 3: Separate SSR and Client States**
```typescript
let hasRead = $state(false);

$effect(() => {
  if (browser) {
    hasRead = $readStore[post.id] === true;
  }
});
```

**Next Steps:**
- [ ] Re-enable stores using Option 2 or 3
- [ ] Test in development with SSR enabled
- [ ] Verify no hydration warnings in browser console
- [ ] Ensure localStorage persistence works

---

### 3. Dynamic Segment Loading from Backend

**Current State:**
- ✅ PostEditor uses real UUIDs
- ❌ Segments are hardcoded in PostEditor.svelte

**Current Code:**
```typescript
const availableSegments = [
  { id: '00000000-0000-0000-0000-000000000001', name: 'Alle brukere' },
  { id: '00000000-0000-0000-0000-000000000002', name: 'Alle i Elkonor-kjeden' },
  // ...
];
```

**Goal:**
- Fetch segments from `GET /api/news/segments` endpoint
- Cache segments in a store or load on component mount
- Handle loading/error states

**Implementation:**
```typescript
// In news.ts API:
export async function getSegments(): Promise<Segment[]> {
  const response = await fetch(`${API_BASE_URL}/api/news/segments`, {
    headers: {
      'X-Company-ID': DEV_COMPANY_ID,
    }
  });
  return await response.json();
}

// In PostEditor.svelte:
let segments = $state<Segment[]>([]);
let loadingSegments = $state(true);

onMount(async () => {
  try {
    segments = await getSegments();
  } catch (err) {
    console.error('Failed to load segments:', err);
    // Fallback to current hardcoded segments
  } finally {
    loadingSegments = false;
  }
});
```

**Next Steps:**
- [ ] Create `GET /api/news/segments` backend endpoint (if not exists)
- [ ] Add `getSegments()` to news.ts API
- [ ] Update PostEditor to fetch segments on mount
- [ ] Add loading spinner while fetching
- [ ] Add error handling with fallback

---

## Medium Priority

### 4. Improve PostEditor UX

**Enhancements:**
- [ ] Add Markdown syntax help (tooltip or collapsible panel)
- [ ] Add preview button even with simple textarea (toggle preview pane)
- [ ] Auto-save draft to localStorage
- [ ] Character count warnings (yellow at 90%, red at 100%)
- [ ] Keyboard shortcuts (Ctrl+B for bold, etc.)

### 5. Better Error Display in Admin

**Current:**
- Errors shown in console
- Generic error messages

**Improvements:**
- [ ] Toast notifications for success/error
- [ ] Detailed validation errors from backend
- [ ] Network error handling (offline, timeout)
- [ ] Retry logic for failed requests

### 6. Post Preview Before Publishing

**Goal:**
- Show how post will look in feed before creating
- Preview in modal like users will see it

**Implementation:**
- [ ] Add "Preview" button in PostEditor
- [ ] Open PostDetail modal with draft data
- [ ] Mark as preview (not real post)
- [ ] Return to editor after preview

---

## Low Priority

### 7. Bulk Operations

- [ ] Select multiple posts
- [ ] Bulk delete
- [ ] Bulk pin/unpin
- [ ] Bulk change category

### 8. Post Scheduling

- [ ] Add publishedAt field to Post type
- [ ] Allow scheduling future posts
- [ ] Backend filters posts by publishedAt <= now()

### 9. Rich Media Support

- [ ] Image upload and embedding
- [ ] Video embeds
- [ ] File attachments

---

## Technical Debt

### 10. Remove Mock Data Fallbacks (When Backend is Stable)

**Current State:**
- All API functions have mock data fallbacks
- Useful for development, but adds complexity

**Goal:**
- Remove fallbacks when backend is production-ready
- Keep mock data in separate test fixtures

### 11. Add TypeScript Strict Mode

**Current:**
- Some `any` types in API responses
- Loose type checking

**Goal:**
- Enable `strict: true` in tsconfig.json
- Fix all type errors
- Add proper types for all API responses

---

## Done ✅

- ✅ Backend CRUD for posts (create, update, delete)
- ✅ Backend markdown support (content_markdown + content_html)
- ✅ Migration 004: company_id on news_post_segments
- ✅ PostEditor with real segment UUIDs
- ✅ Replace Tiptap with simple textarea (stable, no hydration issues)
- ✅ Remove SSR=false hacks from layout files
- ✅ Clean git history (WIP branch created for experiments)
