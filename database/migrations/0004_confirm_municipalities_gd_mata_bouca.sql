-- 0004: confirmar concelho dos clubes GD Mata e GDAC Bouça.
-- GD Mata: Zerozero identifica a cidade como Covilhã e publica morada na Covilhã.
-- GDAC Bouça: a AF Castelo Branco identifica o pavilhão em Cortes de Meio;
-- o Município da Covilhã confirma que Bouça pertence à freguesia de Cortes do Meio.

UPDATE clubs
SET municipality_id = (SELECT id FROM municipalities WHERE slug = 'covilha'),
    updated_at = now()
WHERE slug IN ('gd-mata', 'gdac-bouca');

UPDATE club_sources
SET notes = CASE
    WHEN c.slug = 'gd-mata'
      THEN 'Concelho confirmado: Covilhã. Zerozero identifica a cidade e a morada do Grupo Desportivo da Mata na Covilhã; a AF Castelo Branco também identifica a localidade COVILHÃ nos documentos de competição.'
    WHEN c.slug = 'gdac-bouca'
      THEN 'Concelho confirmado: Covilhã. A AF Castelo Branco identifica o Pavilhão Municipal de Cortes de Meio como recinto do GDAC Bouça; o Município da Covilhã confirma que Bouça é um lugar da freguesia de Cortes do Meio, no concelho da Covilhã.'
    ELSE notes
END
FROM clubs c
WHERE club_sources.club_id = c.id
  AND c.slug IN ('gd-mata', 'gdac-bouca');

DO $$
DECLARE
    unresolved_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO unresolved_count
    FROM clubs
    WHERE slug IN ('gd-mata', 'gdac-bouca')
      AND municipality_id IS NULL;

    IF unresolved_count <> 0 THEN
        RAISE EXCEPTION 'Ainda existem clubes sem concelho confirmado: %', unresolved_count;
    END IF;
END $$;
