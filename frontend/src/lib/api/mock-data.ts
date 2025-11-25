// src/lib/api/mock-data.ts
import type { Post } from '$lib/types/post';
import type { Comment } from '$lib/types/comment';
import type { Reaction } from '$lib/types/reaction';
import type { Segment } from '$lib/types/segment';

export const segments: Segment[] = [
  {
    id: 'segment-all',
    type: 'all',
    name: 'Alle brukere'
  },
  {
    id: 'segment-company-elkonor',
    type: 'company',
    companyId: 'company-elkonor',
    name: 'Alle i Elkonor-kjeden'
  },
  {
    id: 'segment-role-montor',
    type: 'role',
    role: 'montør',
    name: 'Alle montører'
  },
  {
    id: 'segment-role-prosjektleder',
    type: 'role',
    role: 'prosjektleder',
    name: 'Alle prosjektledere'
  }
];

export const posts: Post[] = [
  {
    id: 'post-1',
    title: 'Nytt HMS-krav: Sjekkliste før avreise',
    summary:
      'Fra og med neste uke skal alle montører gjennomføre en enkel HMS-sjekk før avreise til oppdrag.',
    content: `
Det innføres en ny rutine for HMS-sjekk før avreise.

**Dette gjelder:**
- Alle montører
- Alle oppdrag, uansett størrelse
- Alle medlemsbedrifter i Elkonor

Sjekklisten vil være tilgjengelig i kvalitetsystemet, og skal signeres digitalt.
    `.trim(),
    category: 'HMS',
    authorId: 'user-hms-ansvarlig',
    authorName: 'HMS-ansvarlig',
    createdAt: '2025-01-15T08:30:00Z',
    updatedAt: '2025-01-15T08:30:00Z',
    priority: 'critical',
    segmentIds: ['segment-role-montor', 'segment-company-elkonor'],
    isPinned: true
  },
  {
    id: 'post-2',
    title: 'Planlagt vedlikehold på Ordrestyring',
    summary:
      'Ordrestyring vil være utilgjengelig søndag mellom kl. 18 og 20 grunnet planlagt vedlikehold.',
    content: `
Det gjennomføres planlagt vedlikehold på Ordrestyring søndag kl. 18–20.

**Konsekvenser:**
- Ingen nye ordrer kan registreres i perioden
- Pågående arbeid påvirkes ikke ute hos kunde
- Eventuelle problemer rapporteres til support

Vi anbefaler at man planlegger arbeidsflyten slik at dette gir minst mulig påvirkning.
    `.trim(),
    category: 'IT',
    authorId: 'user-it-drift',
    authorName: 'IT-drift',
    createdAt: '2025-01-14T10:00:00Z',
    updatedAt: '2025-01-14T10:00:00Z',
    priority: 'important',
    segmentIds: ['segment-all'],
    isPinned: false
  },
  {
    id: 'post-3',
    title: 'Ny grossistavtale for materiell',
    summary:
      'Vi har reforhandlet grossistavtalen, med bedre betingelser for flere produktområder.',
    content: `
Elkonor har reforhandlet grossistavtalen.

**Hovedpunkter:**
- Bedre betingelser på utvalgte produktgrupper
- Nye rutiner for bestilling via bestillingssystemet
- Oppdatert prisfil vil bli lagt inn automatisk

Detaljert oversikt kommer i eget vedlegg i bestillingssystemet.
    `.trim(),
    category: 'DRIFT',
    authorId: 'user-innkjop',
    authorName: 'Innkjøpsansvarlig',
    createdAt: '2025-01-10T09:15:00Z',
    updatedAt: '2025-01-10T09:15:00Z',
    priority: 'normal',
    segmentIds: ['segment-company-elkonor'],
    isPinned: false
  },
  {
    id: 'post-4',
    title: 'Faglig oppdatering: Nye NEK-endringer',
    summary:
      'Det er kommet endringer i NEK som påvirker utførelse av enkelte installasjoner.',
    content: `
Det er publisert nye endringer i NEK.

**Dette bør du gjøre:**
- Sette av tid til å gå gjennom endringene
- Delta på fagwebinar neste uke
- Oppdatere egne sjekklister der det er relevant

Mer informasjon og lenker finnes i kvalitetsystemet.
    `.trim(),
    category: 'FAG',
    authorId: 'user-fagansvarlig',
    authorName: 'Fagansvarlig',
    createdAt: '2025-01-12T13:00:00Z',
    updatedAt: '2025-01-12T13:00:00Z',
    priority: 'important',
    segmentIds: ['segment-role-montor', 'segment-role-prosjektleder'],
    isPinned: false
  },
  {
    id: 'post-5',
    title: 'Ny funksjon i kvalitetsystemet: Avvik på mobil',
    summary:
      'Du kan nå registrere avvik direkte fra mobilen, inkludert bilder og stemmeopptak.',
    content: `
Kvalitetsystemet har fått støtte for registrering av avvik direkte på mobil.

**Fordeler:**
- Raskere registrering ute på oppdrag
- Mulighet for å ta bilder direkte
- Mulighet for å legge til stemmeopptak

Dette skal gjøre det enklere å rapportere hendelser og nestenulykker.
    `.trim(),
    category: 'HMS',
    authorId: 'user-kvalitet',
    authorName: 'Kvalitetsansvarlig',
    createdAt: '2025-01-09T15:45:00Z',
    updatedAt: '2025-01-09T15:45:00Z',
    priority: 'normal',
    segmentIds: ['segment-all'],
    isPinned: false
  }
];

export const comments: Comment[] = [
  {
    id: 'comment-1',
    postId: 'post-1',
    authorId: 'user-montor-1',
    authorName: 'Montør 1',
    content: 'Kommer sjekklisten også i papirutgave i starten?',
    createdAt: '2025-01-15T09:00:00Z'
  },
  {
    id: 'comment-2',
    postId: 'post-1',
    authorId: 'user-hms-ansvarlig',
    authorName: 'HMS-ansvarlig',
    content: 'Ja, vi legger ved en PDF i kvalitetsystemet som kan skrives ut.',
    createdAt: '2025-01-15T09:30:00Z'
  },
  {
    id: 'comment-3',
    postId: 'post-2',
    authorId: 'user-prosjektleder-1',
    authorName: 'Prosjektleder',
    content:
      'Påvirker dette integrasjonen mot vårt økonomisystem, eller kun selve Ordrestyring?',
    createdAt: '2025-01-14T11:00:00Z'
  }
];

export const reactions: Reaction[] = [
  {
    id: 'reaction-1',
    postId: 'post-1',
    userId: 'user-montor-1',
    type: 'like',
    createdAt: '2025-01-15T09:01:00Z'
  },
  {
    id: 'reaction-2',
    postId: 'post-1',
    userId: 'user-montor-2',
    type: 'love',
    createdAt: '2025-01-15T09:05:00Z'
  },
  {
    id: 'reaction-3',
    postId: 'post-2',
    userId: 'user-prosjektleder-1',
    type: 'like',
    createdAt: '2025-01-14T11:05:00Z'
  },
  {
    id: 'reaction-4',
    postId: 'post-4',
    userId: 'user-montor-3',
    type: 'seen',
    createdAt: '2025-01-12T14:00:00Z'
  }
];

// Enkle hjelpere – kan brukes senere i sider/komponenter

export function getPostById(id: string): Post | undefined {
  return posts.find((p) => p.id === id);
}

export function getCommentsForPost(postId: string): Comment[] {
  return comments.filter((c) => c.postId === postId);
}

export function getReactionsForPost(postId: string): Reaction[] {
  return reactions.filter((r) => r.postId === postId);
}
