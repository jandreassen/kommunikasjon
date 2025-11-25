-- Seed data for development
-- WARNING: This is for development only, not for production

-- Insert test company/tenant IDs
-- Use these UUIDs for testing with X-Company-ID header

-- Test segments
INSERT INTO news_segments (id, company_id, type, name) VALUES
    ('00000000-0000-0000-0000-000000000001', '11111111-1111-1111-1111-111111111111', 'all', 'Alle brukere'),
    ('00000000-0000-0000-0000-000000000002', '11111111-1111-1111-1111-111111111111', 'company', 'Alle i Elkonor-kjeden'),
    ('00000000-0000-0000-0000-000000000003', '11111111-1111-1111-1111-111111111111', 'role', 'Alle montører'),
    ('00000000-0000-0000-0000-000000000004', '11111111-1111-1111-1111-111111111111', 'role', 'Alle prosjektledere')
ON CONFLICT (id) DO NOTHING;

-- Update segment roles
UPDATE news_segments SET role = 'montør' WHERE id = '00000000-0000-0000-0000-000000000003';
UPDATE news_segments SET role = 'prosjektleder' WHERE id = '00000000-0000-0000-0000-000000000004';

-- Test posts
INSERT INTO news_posts (id, company_id, title, summary, content, category, priority, is_pinned, author_id, author_name, created_at, updated_at) VALUES
    (
        '10000000-0000-0000-0000-000000000001',
        '11111111-1111-1111-1111-111111111111',
        'Nytt HMS-krav: Sjekkliste før avreise',
        'Fra og med neste uke skal alle montører gjennomføre en enkel HMS-sjekk før avreise til oppdrag.',
        E'Det innføres en ny rutine for HMS-sjekk før avreise.\n\n**Dette gjelder:**\n- Alle montører\n- Alle oppdrag, uansett størrelse\n- Alle medlemsbedrifter i Elkonor\n\nSjekklisten vil være tilgjengelig i kvalitetsystemet, og skal signeres digitalt.',
        'HMS',
        'critical',
        true,
        '20000000-0000-0000-0000-000000000001',
        'HMS-ansvarlig',
        NOW() - INTERVAL '10 days',
        NOW() - INTERVAL '10 days'
    ),
    (
        '10000000-0000-0000-0000-000000000002',
        '11111111-1111-1111-1111-111111111111',
        'Planlagt vedlikehold på Ordrestyring',
        'Ordrestyring vil være utilgjengelig søndag mellom kl. 18 og 20 grunnet planlagt vedlikehold.',
        E'Det gjennomføres planlagt vedlikehold på Ordrestyring søndag kl. 18–20.\n\n**Konsekvenser:**\n- Ingen nye ordrer kan registreres i perioden\n- Pågående arbeid påvirkes ikke ute hos kunde\n- Eventuelle problemer rapporteres til support\n\nVi anbefaler at man planlegger arbeidsflyten slik at dette gir minst mulig påvirkning.',
        'IT',
        'important',
        false,
        '20000000-0000-0000-0000-000000000002',
        'IT-drift',
        NOW() - INTERVAL '11 days',
        NOW() - INTERVAL '11 days'
    ),
    (
        '10000000-0000-0000-0000-000000000003',
        '11111111-1111-1111-1111-111111111111',
        'Ny grossistavtale for materiell',
        'Vi har reforhandlet grossistavtalen, med bedre betingelser for flere produktområder.',
        E'Elkonor har reforhandlet grossistavtalen.\n\n**Hovedpunkter:**\n- Bedre betingelser på utvalgte produktgrupper\n- Nye rutiner for bestilling via bestillingssystemet\n- Oppdatert prisfil vil bli lagt inn automatisk\n\nDetaljert oversikt kommer i eget vedlegg i bestillingssystemet.',
        'DRIFT',
        'normal',
        false,
        '20000000-0000-0000-0000-000000000003',
        'Innkjøpsansvarlig',
        NOW() - INTERVAL '15 days',
        NOW() - INTERVAL '15 days'
    ),
    (
        '10000000-0000-0000-0000-000000000004',
        '11111111-1111-1111-1111-111111111111',
        'Faglig oppdatering: Nye NEK-endringer',
        'Det er kommet endringer i NEK som påvirker utførelse av enkelte installasjoner.',
        E'Det er publisert nye endringer i NEK.\n\n**Dette bør du gjøre:**\n- Sette av tid til å gå gjennom endringene\n- Delta på fagwebinar neste uke\n- Oppdatere egne sjekklister der det er relevant\n\nMer informasjon og lenker finnes i kvalitetsystemet.',
        'FAG',
        'important',
        false,
        '20000000-0000-0000-0000-000000000004',
        'Fagansvarlig',
        NOW() - INTERVAL '13 days',
        NOW() - INTERVAL '13 days'
    ),
    (
        '10000000-0000-0000-0000-000000000005',
        '11111111-1111-1111-1111-111111111111',
        'Ny funksjon i kvalitetsystemet: Avvik på mobil',
        'Du kan nå registrere avvik direkte fra mobilen, inkludert bilder og stemmeopptak.',
        E'Kvalitetsystemet har fått støtte for registrering av avvik direkte på mobil.\n\n**Fordeler:**\n- Raskere registrering ute på oppdrag\n- Mulighet for å ta bilder direkte\n- Mulighet for å legge til stemmeopptak\n\nDette skal gjøre det enklere å rapportere hendelser og nestenulykker.',
        'HMS',
        'normal',
        false,
        '20000000-0000-0000-0000-000000000005',
        'Kvalitetsansvarlig',
        NOW() - INTERVAL '16 days',
        NOW() - INTERVAL '16 days'
    )
ON CONFLICT (id) DO NOTHING;

-- Link posts to segments
INSERT INTO news_post_segments (post_id, segment_id) VALUES
    ('10000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000003'), -- HMS post -> montører
    ('10000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000002'), -- HMS post -> Elkonor
    ('10000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-000000000001'), -- IT post -> alle
    ('10000000-0000-0000-0000-000000000003', '00000000-0000-0000-0000-000000000002'), -- Drift post -> Elkonor
    ('10000000-0000-0000-0000-000000000004', '00000000-0000-0000-0000-000000000003'), -- Fag post -> montører
    ('10000000-0000-0000-0000-000000000004', '00000000-0000-0000-0000-000000000004'), -- Fag post -> prosjektledere
    ('10000000-0000-0000-0000-000000000005', '00000000-0000-0000-0000-000000000001')  -- HMS post -> alle
ON CONFLICT DO NOTHING;

-- Add some test comments
INSERT INTO news_comments (id, post_id, company_id, author_id, author_name, content, created_at) VALUES
    (
        '30000000-0000-0000-0000-000000000001',
        '10000000-0000-0000-0000-000000000001',
        '11111111-1111-1111-1111-111111111111',
        '20000000-0000-0000-0000-000000000010',
        'Montør 1',
        'Kommer sjekklisten også i papirutgave i starten?',
        NOW() - INTERVAL '9 days'
    ),
    (
        '30000000-0000-0000-0000-000000000002',
        '10000000-0000-0000-0000-000000000001',
        '11111111-1111-1111-1111-111111111111',
        '20000000-0000-0000-0000-000000000001',
        'HMS-ansvarlig',
        'Ja, vi legger ved en PDF i kvalitetsystemet som kan skrives ut.',
        NOW() - INTERVAL '9 days'
    ),
    (
        '30000000-0000-0000-0000-000000000003',
        '10000000-0000-0000-0000-000000000002',
        '11111111-1111-1111-1111-111111111111',
        '20000000-0000-0000-0000-000000000011',
        'Prosjektleder',
        'Påvirker dette integrasjonen mot vårt økonomisystem, eller kun selve Ordrestyring?',
        NOW() - INTERVAL '10 days'
    )
ON CONFLICT (id) DO NOTHING;

-- Add some test reactions
INSERT INTO news_reactions (id, post_id, company_id, user_id, type, created_at) VALUES
    (
        '40000000-0000-0000-0000-000000000001',
        '10000000-0000-0000-0000-000000000001',
        '11111111-1111-1111-1111-111111111111',
        '20000000-0000-0000-0000-000000000010',
        'like',
        NOW() - INTERVAL '9 days'
    ),
    (
        '40000000-0000-0000-0000-000000000002',
        '10000000-0000-0000-0000-000000000001',
        '11111111-1111-1111-1111-111111111111',
        '20000000-0000-0000-0000-000000000011',
        'love',
        NOW() - INTERVAL '9 days'
    ),
    (
        '40000000-0000-0000-0000-000000000003',
        '10000000-0000-0000-0000-000000000002',
        '11111111-1111-1111-1111-111111111111',
        '20000000-0000-0000-0000-000000000011',
        'like',
        NOW() - INTERVAL '10 days'
    ),
    (
        '40000000-0000-0000-0000-000000000004',
        '10000000-0000-0000-0000-000000000004',
        '11111111-1111-1111-1111-111111111111',
        '20000000-0000-0000-0000-000000000012',
        'seen',
        NOW() - INTERVAL '12 days'
    )
ON CONFLICT DO NOTHING;

-- Add some read receipts
INSERT INTO news_read_receipts (id, post_id, company_id, user_id, first_read_at, last_read_at, read_count) VALUES
    (
        '50000000-0000-0000-0000-000000000001',
        '10000000-0000-0000-0000-000000000001',
        '11111111-1111-1111-1111-111111111111',
        '20000000-0000-0000-0000-000000000010',
        NOW() - INTERVAL '9 days',
        NOW() - INTERVAL '8 days',
        2
    ),
    (
        '50000000-0000-0000-0000-000000000002',
        '10000000-0000-0000-0000-000000000001',
        '11111111-1111-1111-1111-111111111111',
        '20000000-0000-0000-0000-000000000011',
        NOW() - INTERVAL '9 days',
        NOW() - INTERVAL '9 days',
        1
    ),
    (
        '50000000-0000-0000-0000-000000000003',
        '10000000-0000-0000-0000-000000000002',
        '11111111-1111-1111-1111-111111111111',
        '20000000-0000-0000-0000-000000000011',
        NOW() - INTERVAL '10 days',
        NOW() - INTERVAL '10 days',
        1
    )
ON CONFLICT DO NOTHING;

-- Show instructions
SELECT 'Seed data loaded successfully!' as status;
SELECT 'Use X-Company-ID: 11111111-1111-1111-1111-111111111111 for testing' as instruction;
