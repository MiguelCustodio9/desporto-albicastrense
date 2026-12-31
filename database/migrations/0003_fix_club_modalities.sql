-- 0003: corrigir associações de modalidades dos clubes iniciais.
-- A migração 0002 criou os clubes e as fontes, mas não gravou as modalidades.
-- ACD Ladoeiro é o clube; a equipa identificada na competição é a equipa B.

INSERT INTO club_modalities (club_id, modality_id)
SELECT c.id, m.id
FROM (VALUES
    ('acr-atalaia-do-campo', 'Futebol'),
    ('adc-pedrogao-de-sao-pedro', 'Futebol'),
    ('arc-oleiros', 'Futebol'),
    ('gd-aguias-do-moradal', 'Futebol'),
    ('ca-fundao', 'Futebol'),
    ('gd-vitoria-de-sernache-b', 'Futebol'),
    ('cu-idanhense', 'Futebol'),
    ('cd-alcains', 'Futebol'),
    ('adc-proenca-a-nova', 'Futebol'),
    ('ud-belmonte', 'Futebol'),
    ('acrd-cabecudo', 'Futebol'),
    ('acd-ladoeiro', 'Futsal'),
    ('ud-cariense', 'Futsal'),
    ('carvalhal-formoso', 'Futsal'),
    ('carvalhense-fc', 'Futsal'),
    ('cb-oleiros', 'Futsal'),
    ('cp-ferro', 'Futsal'),
    ('gd-mata', 'Futsal'),
    ('gdac-bouca', 'Futsal'),
    ('juventude-do-peso', 'Futsal'),
    ('nj-proenca-a-nova', 'Futsal'),
    ('penamacorense', 'Futsal'),
    ('sl-aguias-do-dominguiso', 'Futsal')
) AS seed(slug, modality_name)
JOIN clubs c ON c.slug = seed.slug
JOIN modalities m ON m.name = seed.modality_name
ON CONFLICT (club_id, modality_id) DO NOTHING;

UPDATE club_sources
SET notes = 'A equipa identificada na competição é o ACD Ladoeiro B. O registo do clube mantém-se como ACD Ladoeiro; a equipa B deverá ser registada ao nível de teams.'
WHERE club_id = (SELECT id FROM clubs WHERE slug = 'acd-ladoeiro')
  AND source_type = 'competition_index';

-- Esta consulta de controlo deve devolver 23 associações.
DO $$
DECLARE
    association_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO association_count
    FROM club_modalities cm
    JOIN clubs c ON c.id = cm.club_id
    WHERE c.slug IN (
        'acr-atalaia-do-campo', 'adc-pedrogao-de-sao-pedro',
        'arc-oleiros', 'gd-aguias-do-moradal', 'ca-fundao',
        'gd-vitoria-de-sernache-b', 'cu-idanhense', 'cd-alcains',
        'adc-proenca-a-nova', 'ud-belmonte', 'acrd-cabecudo',
        'acd-ladoeiro', 'ud-cariense', 'carvalhal-formoso',
        'carvalhense-fc', 'cb-oleiros', 'cp-ferro', 'gd-mata',
        'gdac-bouca', 'juventude-do-peso', 'nj-proenca-a-nova',
        'penamacorense', 'sl-aguias-do-dominguiso'
    );

    IF association_count <> 23 THEN
        RAISE EXCEPTION 'Esperadas 23 associações de modalidade, encontradas %', association_count;
    END IF;
END $$;
