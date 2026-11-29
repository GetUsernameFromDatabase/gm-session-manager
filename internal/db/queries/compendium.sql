-- name: GetCompendiumSource :one
SELECT * FROM compendium_sources
WHERE source_key = ?;

-- A new source gets the caller's priority (compendium.DefaultRank below the
-- current maximum); a re-import keeps the GM's order but refreshes the date.
-- name: UpsertCompendiumSource :exec
INSERT INTO compendium_sources (source_key, path, hash, edition, license, attribution, published, priority)
VALUES (sqlc.arg(source_key), sqlc.arg(path), sqlc.arg(hash), sqlc.arg(edition), sqlc.arg(license), sqlc.arg(attribution), sqlc.arg(published), sqlc.arg(priority))
ON CONFLICT (source_key) DO UPDATE
SET path = excluded.path, hash = excluded.hash, edition = excluded.edition,
    license = excluded.license, attribution = excluded.attribution,
    published = excluded.published, last_imported = CURRENT_TIMESTAMP;

-- UpsertCompendiumEntry keeps the row id across re-imports so combatants and
-- entities that reference it stay linked. Unchanged content is not rewritten.
-- name: UpsertCompendiumEntry :exec
INSERT INTO compendium_entries (
    kind, slug, name, source_key, data_json, body_text, content_hash
) VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (kind, slug, source_key) DO UPDATE
SET name = excluded.name, data_json = excluded.data_json,
    body_text = excluded.body_text, content_hash = excluded.content_hash,
    imported_at = CURRENT_TIMESTAMP
WHERE compendium_entries.content_hash <> excluded.content_hash;

-- name: ListCompendiumKeysBySource :many
SELECT id, kind, slug FROM compendium_entries
WHERE source_key = ?;

-- name: DeleteCompendiumEntry :exec
DELETE FROM compendium_entries
WHERE id = ?;

-- name: GetCompendiumEntry :one
SELECT * FROM compendium_entries
WHERE id = ?;

-- Player homebrew never shadows an imported or GM entry of the same slug;
-- among the rest the source with the lowest priority wins, then the newest.
-- Lookups ignore the campaign's sources: a sheet may use an unticked one.
-- name: GetCompendiumEntryBySlug :one
SELECT e.* FROM compendium_entries AS e
JOIN compendium_sources AS s ON s.source_key = e.source_key
WHERE e.kind = ? AND e.slug = ?
ORDER BY e.scoped, s.priority, s.published DESC, e.id
LIMIT 1;

-- GetCompendiumEntryBySlugSource finds the copy of a slug from one source, as a sheet pins it.
-- name: GetCompendiumEntryBySlugSource :one
SELECT * FROM compendium_entries
WHERE kind = ? AND slug = ? AND source_key = ?
ORDER BY scoped, id
LIMIT 1;

-- ListEntrySourcesBySlugs lists every copy of the slugs a sheet uses, best
-- first per slug (the first row is the copy priority picks); player homebrew
-- not linked to the campaign is skipped.
-- name: ListEntrySourcesBySlugs :many
SELECT e.id, e.slug, e.source_key, s.edition
FROM compendium_entries AS e
JOIN compendium_sources AS s ON s.source_key = e.source_key
WHERE e.kind = sqlc.arg(kind) AND e.slug IN (sqlc.slice(slugs))
  AND (e.scoped = 0 OR EXISTS (
    SELECT 1 FROM compendium_campaigns AS cc
    WHERE cc.entry_id = e.id AND cc.campaign_id = sqlc.arg(campaign_id)))
ORDER BY e.slug, e.scoped, s.priority, s.published DESC, e.id;

-- GetCompendiumEntryByName finds an entry by name in any case, as an
-- inventory names its items.
-- name: GetCompendiumEntryByName :one
SELECT e.* FROM compendium_entries AS e
JOIN compendium_sources AS s ON s.source_key = e.source_key
WHERE e.kind = ? AND lower(e.name) = lower(sqlc.arg(name))
ORDER BY e.scoped, s.priority, s.published DESC, e.id
LIMIT 1;

-- ListEntryCopies is every source holding a (kind, slug), best first, for the
-- entry page's "Also in" list.
-- name: ListEntryCopies :many
SELECT e.id, e.source_key, s.edition, s.attribution, s.priority
FROM compendium_entries AS e
JOIN compendium_sources AS s ON s.source_key = e.source_key
WHERE e.kind = ? AND e.slug = ?
ORDER BY e.scoped, s.priority, s.published DESC, e.id;

-- CountSharedBySource is each source's shared entries, and how many of them
-- lists show (campaign_top) rather than another source's copy. A source the
-- campaign leaves out still counts (none shown), as its shared list does.
--
-- Overlaps between sources (here and in the queries below) are for deciding
-- their priority: an entry is shared when another source the campaign allows
-- (all of them for campaign 0) holds its kind and slug. Player homebrew
-- (scoped) never counts: it always ranks last.
-- name: CountSharedBySource :many
SELECT e.source_key, count(*) AS shared,
    CAST(COALESCE(sum(e.id IN (SELECT id FROM campaign_top WHERE campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER))), 0) AS INTEGER) AS shown
FROM compendium_entries AS e
WHERE e.scoped = 0
  AND EXISTS (SELECT 1 FROM compendium_entries AS o
      WHERE o.kind = e.kind AND o.slug = e.slug AND o.source_key <> e.source_key AND o.scoped = 0
        AND (CAST(sqlc.arg(campaign_id) AS INTEGER) = 0 OR o.source_key = 'homebrew'
             OR EXISTS (SELECT 1 FROM campaign_sources AS cs WHERE cs.campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER) AND cs.source_key = o.source_key)))
GROUP BY e.source_key;

-- CountEntriesBySource is each source's entries (player homebrew left out)
-- and how many of them lists show in the campaign (campaign_top; 0 is the
-- whole compendium). A source the campaign leaves out shows none.
-- name: CountEntriesBySource :many
SELECT e.source_key, count(*) AS total,
    CAST(COALESCE(sum(e.id IN (SELECT id FROM campaign_top WHERE campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER))), 0) AS INTEGER) AS visible
FROM compendium_entries AS e
WHERE e.scoped = 0
GROUP BY e.source_key;

-- ListSharedWith is the other sources a source shares entries with, most first.
-- name: ListSharedWith :many
SELECT o.source_key, count(*) AS n
FROM compendium_entries AS e
JOIN compendium_entries AS o ON o.kind = e.kind AND o.slug = e.slug AND o.source_key <> e.source_key
WHERE e.source_key = CAST(sqlc.arg(source_key) AS TEXT) AND e.scoped = 0 AND o.scoped = 0
  AND (CAST(sqlc.arg(campaign_id) AS INTEGER) = 0 OR o.source_key = 'homebrew'
       OR EXISTS (SELECT 1 FROM campaign_sources AS cs WHERE cs.campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER) AND cs.source_key = o.source_key))
GROUP BY o.source_key
ORDER BY n DESC, o.source_key;

-- ListSharedEntries browses a source's shared entries like
-- ListCompendiumByKind, whose columns it repeats so its rows convert; with
-- narrows them to those one other source holds ('' for any). only flips it
-- to the entries no other source holds (with is then '').
-- name: ListSharedEntries :many
SELECT e.id, e.kind, e.slug, e.name, e.source_key, CAST(e.source_key = 'homebrew' AS BOOLEAN) AS is_homebrew,
    CAST(COALESCE((SELECT group_concat(c.value, ' ') FROM json_each(e.data_json, '$.classes') AS c), json_extract(e.data_json, '$.subclass_of'), '') AS TEXT) AS classes,
    CAST(COALESCE(json_extract(e.data_json, '$.category'), '') AS TEXT) AS category,
    CAST(COALESCE(json_extract(e.data_json, '$.size'), '') AS TEXT) AS size,
    CAST(COALESCE(json_extract(e.data_json, '$.alignment'), '') AS TEXT) AS alignment,
    CAST(COALESCE(CASE e.kind WHEN 'monster' THEN json_extract(e.data_json, '$.cr')
        WHEN 'spell' THEN json_extract(e.data_json, '$.level')
        WHEN 'item' THEN json_extract(e.data_json, '$.rarity') END, '') AS TEXT) AS figure
FROM compendium_entries AS e
WHERE e.source_key = CAST(sqlc.arg(source_key) AS TEXT) AND e.scoped = 0
  AND (CAST(sqlc.arg(kind) AS TEXT) = '' OR instr(',' || CAST(sqlc.arg(kind) AS TEXT) || ',', ',' || e.kind || ',') > 0)
  AND (e.name > CAST(sqlc.arg(after_name) AS TEXT) OR (e.name = CAST(sqlc.arg(after_name) AS TEXT) AND e.id > sqlc.arg(after_id)))
  AND EXISTS (SELECT 1 FROM compendium_entries AS o
      WHERE o.kind = e.kind AND o.slug = e.slug AND o.source_key <> e.source_key AND o.scoped = 0
        AND (CAST(sqlc.arg(with) AS TEXT) = '' OR o.source_key = CAST(sqlc.arg(with) AS TEXT))
        AND (CAST(sqlc.arg(campaign_id) AS INTEGER) = 0 OR o.source_key = 'homebrew'
             OR EXISTS (SELECT 1 FROM campaign_sources AS cs WHERE cs.campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER) AND cs.source_key = o.source_key)))
      <> CAST(sqlc.arg(only) AS BOOLEAN)
ORDER BY e.name, e.id
LIMIT sqlc.arg(page_size);

-- CountSharedByKind counts ListSharedEntries' rows by kind, for its chips.
-- name: CountSharedByKind :many
SELECT e.kind, count(*) AS n
FROM compendium_entries AS e
WHERE e.source_key = CAST(sqlc.arg(source_key) AS TEXT) AND e.scoped = 0
  AND EXISTS (SELECT 1 FROM compendium_entries AS o
      WHERE o.kind = e.kind AND o.slug = e.slug AND o.source_key <> e.source_key AND o.scoped = 0
        AND (CAST(sqlc.arg(with) AS TEXT) = '' OR o.source_key = CAST(sqlc.arg(with) AS TEXT))
        AND (CAST(sqlc.arg(campaign_id) AS INTEGER) = 0 OR o.source_key = 'homebrew'
             OR EXISTS (SELECT 1 FROM campaign_sources AS cs WHERE cs.campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER) AND cs.source_key = o.source_key)))
      <> CAST(sqlc.arg(only) AS BOOLEAN)
GROUP BY e.kind
ORDER BY e.kind;

-- ListSharedOrder is every copy the campaign sees of a source's shared
-- entries, in campaign_top's order: the first of a (kind, slug) is the one
-- lists show. The source's own copy is left out where the campaign does not
-- allow it, since it is never shown there.
-- name: ListSharedOrder :many
SELECT e.kind, e.slug, o.source_key
FROM compendium_entries AS e
JOIN compendium_entries AS o ON o.kind = e.kind AND o.slug = e.slug AND o.scoped = 0
JOIN compendium_sources AS s ON s.source_key = o.source_key
WHERE e.source_key = CAST(sqlc.arg(source_key) AS TEXT) AND e.scoped = 0
  AND (CAST(sqlc.arg(campaign_id) AS INTEGER) = 0 OR o.source_key = 'homebrew'
       OR EXISTS (SELECT 1 FROM campaign_sources AS cs WHERE cs.campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER) AND cs.source_key = o.source_key))
  AND EXISTS (SELECT 1 FROM compendium_entries AS x
      WHERE x.kind = e.kind AND x.slug = e.slug AND x.source_key <> e.source_key AND x.scoped = 0
        AND (CAST(sqlc.arg(campaign_id) AS INTEGER) = 0 OR x.source_key = 'homebrew'
             OR EXISTS (SELECT 1 FROM campaign_sources AS cs WHERE cs.campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER) AND cs.source_key = x.source_key)))
ORDER BY e.kind, e.slug, s.priority, s.published DESC, o.id;

-- name: ListCompendiumSources :many
SELECT * FROM compendium_sources
ORDER BY priority, published DESC, source_key;

-- MaxSourcePriority is the lowest-ranked source's priority; homebrew is left out.
-- name: MaxSourcePriority :one
SELECT CAST(COALESCE(MAX(priority), 0) AS INTEGER) FROM compendium_sources
WHERE source_key <> 'homebrew';

-- name: SetCompendiumSourcePriority :exec
UPDATE compendium_sources SET priority = ?
WHERE source_key = ?;

-- Removing a book deletes its entries by cascade (the FTS and habitat rows go
-- with them; combatants and entities that referenced one keep their row with
-- the link cleared). Homebrew is not a book.
-- name: DeleteCompendiumSource :exec
DELETE FROM compendium_sources
WHERE source_key = ? AND source_key <> 'homebrew';

-- ListCompendiumByKind reads one kind, or every kind when kind is '', after
-- the (name, id) cursor; names repeat, so id breaks ties.
--
-- Browse (here and below), random and search show player homebrew (scoped)
-- only in the campaigns it is linked to; campaign_id 0 is the GM, who sees it
-- all (perm.CanSeeEntry). campaign_top ranks over the sources the campaign
-- allows, so an unticked book's entry falls back to the next allowed copy,
-- and applies that scoping itself: a scoped entry is in it only for the
-- campaigns it is linked to.
--
-- facets (here and below) is Picks.Filter's JSON array of conditions; an
-- entry fails when it has no picked value in some condition of its own kind,
-- so a kind's facets restrict only its entries. The NOT EXISTS clause is
-- copied into RandomCompendiumEntry, SearchCompendium and CountFacetValues:
-- change all four together.
-- name: ListCompendiumByKind :many
SELECT e.id, e.kind, e.slug, e.name, e.source_key, CAST(e.source_key = 'homebrew' AS BOOLEAN) AS is_homebrew,
    CAST(COALESCE((SELECT group_concat(c.value, ' ') FROM json_each(e.data_json, '$.classes') AS c), json_extract(e.data_json, '$.subclass_of'), '') AS TEXT) AS classes,
    CAST(COALESCE(json_extract(e.data_json, '$.category'), '') AS TEXT) AS category,
    CAST(COALESCE(json_extract(e.data_json, '$.size'), '') AS TEXT) AS size,
    CAST(COALESCE(json_extract(e.data_json, '$.alignment'), '') AS TEXT) AS alignment,
    CAST(COALESCE(CASE e.kind WHEN 'monster' THEN json_extract(e.data_json, '$.cr')
        WHEN 'spell' THEN json_extract(e.data_json, '$.level')
        WHEN 'item' THEN json_extract(e.data_json, '$.rarity') END, '') AS TEXT) AS figure
FROM compendium_entries AS e
WHERE e.id IN (SELECT id FROM campaign_top WHERE campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER))
  AND (CAST(sqlc.arg(kind) AS TEXT) = '' OR instr(',' || CAST(sqlc.arg(kind) AS TEXT) || ',', ',' || e.kind || ',') > 0)
  AND (e.name > CAST(sqlc.arg(after_name) AS TEXT) OR (e.name = CAST(sqlc.arg(after_name) AS TEXT) AND e.id > sqlc.arg(after_id)))
  AND NOT EXISTS (SELECT 1 FROM json_each(COALESCE(NULLIF(CAST(sqlc.arg(facets) AS TEXT), ''), '[]')) AS f
    WHERE json_extract(f.value, '$.kind') = e.kind
      AND NOT EXISTS (SELECT 1 FROM json_each(f.value, '$.values') AS v WHERE CASE json_extract(f.value, '$.match')
        WHEN 'habitat' THEN EXISTS (SELECT 1 FROM monster_habitats AS h WHERE h.entry_id = e.id AND h.habitat = v.value)
        WHEN 'word' THEN instr(lower(COALESCE(json_extract(e.data_json, json_extract(f.value, '$.path')), '')), v.value) > 0
        ELSE EXISTS (SELECT 1 FROM json_each(e.data_json, json_extract(f.value, '$.path')) AS x WHERE lower(CAST(x.value AS TEXT)) = v.value)
      END))
ORDER BY e.name, e.id
LIMIT sqlc.arg(page_size);

-- RandomCompendiumEntry picks one entry the same list would show (same
-- facets clause as ListCompendiumByKind).
-- name: RandomCompendiumEntry :one
SELECT e.id FROM compendium_entries AS e
WHERE e.id IN (SELECT id FROM campaign_top WHERE campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER))
  AND (CAST(sqlc.arg(kind) AS TEXT) = '' OR instr(',' || CAST(sqlc.arg(kind) AS TEXT) || ',', ',' || e.kind || ',') > 0)
  AND NOT EXISTS (SELECT 1 FROM json_each(COALESCE(NULLIF(CAST(sqlc.arg(facets) AS TEXT), ''), '[]')) AS f
    WHERE json_extract(f.value, '$.kind') = e.kind
      AND NOT EXISTS (SELECT 1 FROM json_each(f.value, '$.values') AS v WHERE CASE json_extract(f.value, '$.match')
        WHEN 'habitat' THEN EXISTS (SELECT 1 FROM monster_habitats AS h WHERE h.entry_id = e.id AND h.habitat = v.value)
        WHEN 'word' THEN instr(lower(COALESCE(json_extract(e.data_json, json_extract(f.value, '$.path')), '')), v.value) > 0
        ELSE EXISTS (SELECT 1 FROM json_each(e.data_json, json_extract(f.value, '$.path')) AS x WHERE lower(CAST(x.value AS TEXT)) = v.value)
      END))
ORDER BY random()
LIMIT 1;

-- ListHomebrew is every homebrew entry with its author's name (empty for the
-- GM's), for the GM.
-- name: ListHomebrew :many
SELECT e.id, e.kind, e.slug, e.name, e.scoped, e.owner_character_id,
    CAST(COALESCE(c.name, '') AS TEXT) AS owner_name
FROM compendium_entries AS e
LEFT JOIN characters AS c ON c.id = e.owner_character_id
WHERE e.source_key = 'homebrew'
ORDER BY e.scoped, e.kind, e.name;

-- name: ListHomebrewByOwner :many
SELECT id, kind, slug, name FROM compendium_entries
WHERE source_key = 'homebrew' AND owner_character_id = ?
ORDER BY kind, name;

-- name: ListHomebrewLinks :many
SELECT l.entry_id, l.campaign_id, c.name AS campaign_name
FROM compendium_campaigns AS l
JOIN campaigns AS c ON c.id = l.campaign_id
ORDER BY c.name;

-- name: ListEntryCampaigns :many
SELECT campaign_id FROM compendium_campaigns
WHERE entry_id = ?;

-- name: LinkEntryCampaign :exec
INSERT INTO compendium_campaigns (entry_id, campaign_id)
VALUES (?, ?)
ON CONFLICT DO NOTHING;

-- name: UnlinkEntryCampaign :exec
DELETE FROM compendium_campaigns
WHERE entry_id = ? AND campaign_id = ?;

-- SearchCompendium ranks like campaign_top, over the FTS hits only (59 to
-- 34 ms per keystroke on 7,615 entries): change both together. Its facets
-- clause is that of ListCompendiumByKind.
-- name: SearchCompendium :many
SELECT e.id, e.kind, e.slug, e.name, e.source_key, CAST(e.source_key = 'homebrew' AS BOOLEAN) AS is_homebrew,
    CAST(COALESCE((SELECT group_concat(c.value, ' ') FROM json_each(e.data_json, '$.classes') AS c), json_extract(e.data_json, '$.subclass_of'), '') AS TEXT) AS classes,
    CAST(COALESCE(json_extract(e.data_json, '$.category'), '') AS TEXT) AS category,
    CAST(COALESCE(json_extract(e.data_json, '$.size'), '') AS TEXT) AS size,
    CAST(COALESCE(json_extract(e.data_json, '$.alignment'), '') AS TEXT) AS alignment,
    CAST(COALESCE(CASE e.kind WHEN 'monster' THEN json_extract(e.data_json, '$.cr')
        WHEN 'spell' THEN json_extract(e.data_json, '$.level')
        WHEN 'item' THEN json_extract(e.data_json, '$.rarity') END, '') AS TEXT) AS figure
FROM compendium_fts
JOIN compendium_entries AS e ON e.id = compendium_fts.rowid
JOIN compendium_sources AS s ON s.source_key = e.source_key
WHERE compendium_fts MATCH CAST(sqlc.arg(query) AS TEXT)
  AND (CAST(sqlc.arg(campaign_id) AS INTEGER) = 0 OR e.source_key = 'homebrew'
       OR EXISTS (SELECT 1 FROM campaign_sources AS cs WHERE cs.campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER) AND cs.source_key = e.source_key))
  AND (e.scoped = 0 OR CAST(sqlc.arg(campaign_id) AS INTEGER) = 0
       OR EXISTS (SELECT 1 FROM compendium_campaigns AS l WHERE l.entry_id = e.id AND l.campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER)))
  AND NOT EXISTS (
    SELECT 1 FROM compendium_entries AS b
    JOIN compendium_sources AS bs ON bs.source_key = b.source_key
    WHERE b.kind = e.kind AND b.slug = e.slug
      AND (CAST(sqlc.arg(campaign_id) AS INTEGER) = 0 OR b.source_key = 'homebrew'
           OR EXISTS (SELECT 1 FROM campaign_sources AS cs WHERE cs.campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER) AND cs.source_key = b.source_key))
      AND (b.scoped = 0 OR CAST(sqlc.arg(campaign_id) AS INTEGER) = 0
           OR EXISTS (SELECT 1 FROM compendium_campaigns AS l WHERE l.entry_id = b.id AND l.campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER)))
      -- The dates swap sides: a newer b ranks before e (published DESC).
      AND (b.scoped, bs.priority, s.published, b.id)
        < (e.scoped, s.priority, bs.published, e.id))
  AND (CAST(sqlc.arg(kind) AS TEXT) = '' OR instr(',' || CAST(sqlc.arg(kind) AS TEXT) || ',', ',' || e.kind || ',') > 0)
  AND NOT EXISTS (SELECT 1 FROM json_each(COALESCE(NULLIF(CAST(sqlc.arg(facets) AS TEXT), ''), '[]')) AS f
    WHERE json_extract(f.value, '$.kind') = e.kind
      AND NOT EXISTS (SELECT 1 FROM json_each(f.value, '$.values') AS v WHERE CASE json_extract(f.value, '$.match')
        WHEN 'habitat' THEN EXISTS (SELECT 1 FROM monster_habitats AS h WHERE h.entry_id = e.id AND h.habitat = v.value)
        WHEN 'word' THEN instr(lower(COALESCE(json_extract(e.data_json, json_extract(f.value, '$.path')), '')), v.value) > 0
        ELSE EXISTS (SELECT 1 FROM json_each(e.data_json, json_extract(f.value, '$.path')) AS x WHERE lower(CAST(x.value AS TEXT)) = v.value)
      END))
ORDER BY compendium_fts.rank
LIMIT sqlc.arg(max_results);

-- CreateHomebrew writes a GM entry (no owner, global) or a player's (owner
-- set, scoped to the campaigns it is linked to).
-- name: CreateHomebrew :one
INSERT INTO compendium_entries (
    kind, slug, name, source_key, data_json, body_text, content_hash, owner_character_id, scoped
) VALUES (?, ?, ?, 'homebrew', ?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateHomebrew :exec
UPDATE compendium_entries
SET name = ?, data_json = ?, body_text = ?, content_hash = ?, imported_at = CURRENT_TIMESTAMP
WHERE id = ? AND source_key = 'homebrew';

-- name: DeleteHomebrew :exec
DELETE FROM compendium_entries
WHERE id = ? AND source_key = 'homebrew';

-- CountCompendium counts what browsing lists: the top copy of each entry,
-- with player homebrew only in its campaigns.
-- name: CountCompendium :many
SELECT e.kind, count(*) AS n FROM compendium_entries AS e
WHERE e.id IN (SELECT id FROM campaign_top WHERE campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER))
GROUP BY e.kind
ORDER BY e.kind;

-- ListSpellsForClass lists the spells a player in campaign_id may see (0: all).
-- name: ListSpellsForClass :many
SELECT e.id, e.slug, e.name, e.source_key, CAST(json_extract(e.data_json, '$.level') AS INTEGER) AS level
FROM compendium_entries AS e
WHERE e.kind = 'spell' AND e.id IN (SELECT id FROM campaign_top WHERE campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER))
  AND CAST(json_extract(e.data_json, '$.level') AS INTEGER) <= CAST(sqlc.arg(max_level) AS INTEGER)
  AND EXISTS (SELECT 1 FROM json_each(e.data_json, '$.classes') AS c WHERE c.value = CAST(sqlc.arg(class_slug) AS TEXT))
ORDER BY level, e.name;

-- name: ListItemsByCategory :many
SELECT e.name, CAST(COALESCE(json_extract(e.data_json, '$.desc'), '') AS TEXT) AS description
FROM compendium_entries AS e
WHERE e.kind = 'item' AND e.id IN (SELECT id FROM campaign_top WHERE campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER))
  AND json_extract(e.data_json, '$.category') = CAST(sqlc.arg(category) AS TEXT)
ORDER BY e.name;

-- ListMasteryWeapons are the weapons with a mastery property a player in
-- campaign_id may see (0: all), for choosing Weapon Mastery. Only mundane
-- weapons: a kind is chosen, and magic variants (rarity set) are not kinds.
-- name: ListMasteryWeapons :many
SELECT e.name, CAST(json_extract(e.data_json, '$.mastery') AS TEXT) AS mastery
FROM compendium_entries AS e
WHERE e.kind = 'item' AND e.id IN (SELECT id FROM campaign_top WHERE campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER))
  AND COALESCE(json_extract(e.data_json, '$.mastery'), '') != ''
  AND COALESCE(json_extract(e.data_json, '$.rarity'), '') = ''
ORDER BY e.name;

-- ListSubclassesOf is what the subclass pickers offer in campaign_id (0: all).
-- name: ListSubclassesOf :many
SELECT id, slug, name, source_key, data_json FROM compendium_entries
WHERE kind = 'subclass' AND id IN (SELECT id FROM campaign_top WHERE campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER)) AND json_extract(data_json, '$.subclass_of') = CAST(sqlc.arg(class_slug) AS TEXT)
ORDER BY name;

-- ListSubracesOf is what the wizard offers as variants of a species in
-- campaign_id (0: all).
-- name: ListSubracesOf :many
SELECT e.id, e.slug, e.name, e.source_key FROM compendium_entries AS e
WHERE e.kind = 'species' AND e.id IN (SELECT id FROM campaign_top WHERE campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER))
  AND json_extract(e.data_json, '$.subrace_of') = CAST(sqlc.arg(species_slug) AS TEXT)
ORDER BY e.name;

-- ListCompendiumBySlugs reads the entries a sheet links to, in one query: the
-- copy campaign_top would pick for campaign 0, found through the (kind, slug) index
-- instead of ranking the whole compendium on every sheet render.
-- name: ListCompendiumBySlugs :many
SELECT e.id, e.slug, e.name, e.data_json, e.source_key, e.scoped FROM compendium_entries AS e
JOIN compendium_sources AS s ON s.source_key = e.source_key
WHERE e.kind = sqlc.arg(kind) AND e.slug IN (sqlc.slice(slugs))
  AND NOT EXISTS (
    SELECT 1 FROM compendium_entries AS b
    JOIN compendium_sources AS bs ON bs.source_key = b.source_key
    WHERE b.kind = e.kind AND b.slug = e.slug
      -- The dates swap sides: a newer b ranks before e (published DESC).
      AND (b.scoped, bs.priority, s.published, b.id)
        < (e.scoped, s.priority, bs.published, e.id))
ORDER BY e.slug;

-- ListCompendiumNames is what pickers offer: species versions are left out,
-- since picking the base and then its lineage grants more. subrace_of names
-- a subrace's base: the wizard offers those as variants, free-text pickers
-- suggest them. Only entries a player in campaign_id may see (0: all).
-- name: ListCompendiumNames :many
SELECT e.id, e.kind, e.slug, e.name, e.source_key, CAST(COALESCE(json_extract(e.data_json, '$.subrace_of'), '') AS TEXT) AS subrace_of
FROM compendium_entries AS e
WHERE e.kind = sqlc.arg(kind) AND e.id IN (SELECT id FROM campaign_top WHERE campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER))
  AND json_extract(e.data_json, '$.version_of') IS NULL
ORDER BY e.name;

-- BindMonsterImages guesses a link for a data folder's monsters that never
-- had one; a link the GM set or cleared ('') is kept.
-- name: BindMonsterImages :exec
UPDATE compendium_entries SET image_url = sqlc.arg(prefix) || slug || '.png'
WHERE kind = 'monster' AND image_url IS NULL AND source_key = sqlc.arg(source_key);

-- BindMonsterImage sets the picture a data source names for one of its
-- monsters; a link the GM set or cleared ('') is kept.
-- name: BindMonsterImage :exec
UPDATE compendium_entries SET image_url = sqlc.arg(image_url)
WHERE kind = 'monster' AND image_url IS NULL AND source_key = sqlc.arg(source_key) AND slug = sqlc.arg(slug);

-- name: SetCompendiumImage :execrows
UPDATE compendium_entries SET image_url = ?
WHERE id = ? AND kind = 'monster';

-- The habitat grid filters monsters by name only (not body text); instr
-- needs no escaping of % and _.
-- name: ListMonstersByName :many
SELECT id, name FROM compendium_entries
WHERE kind = 'monster' AND id IN (SELECT id FROM campaign_top WHERE campaign_id = 0)
  AND instr(lower(name), lower(CAST(sqlc.arg(filter) AS TEXT))) > 0
ORDER BY name, id;

-- name: ListMonsterHabitats :many
SELECT entry_id, habitat FROM monster_habitats;

-- CountFacetValues counts, for one kind in the campaign's scope, each value of
-- each facet in defs (FacetDefs' JSON): n over all the kind's entries, matched
-- over those that pass the picked facets (facets) other than the value's own
-- facet. Values are lower case except habitats; a word facet's value is the
-- whole text (the page splits it). The matched clause is that of
-- ListCompendiumByKind, skipping the row's own key: change them together.
-- name: CountFacetValues :many
WITH facet_rows AS (
    SELECT e.id, e.kind, e.data_json,
        CAST(json_extract(d.value, '$.key') AS TEXT) AS facet,
        CAST(lower(CAST(x.value AS TEXT)) AS TEXT) AS val
    FROM compendium_entries AS e
    JOIN json_each(CAST(sqlc.arg(defs) AS TEXT)) AS d
    JOIN json_each(e.data_json, json_extract(d.value, '$.path')) AS x
    WHERE e.kind = CAST(sqlc.arg(kind) AS TEXT)
      AND e.id IN (SELECT id FROM campaign_top WHERE campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER))
      AND json_extract(d.value, '$.match') <> 'habitat'
      AND x.value IS NOT NULL
    UNION ALL
    SELECT e.id, e.kind, e.data_json,
        CAST(json_extract(d.value, '$.key') AS TEXT) AS facet,
        CAST(h.habitat AS TEXT) AS val
    FROM compendium_entries AS e
    JOIN json_each(CAST(sqlc.arg(defs) AS TEXT)) AS d
    JOIN monster_habitats AS h ON h.entry_id = e.id
    WHERE e.kind = CAST(sqlc.arg(kind) AS TEXT)
      AND e.id IN (SELECT id FROM campaign_top WHERE campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER))
      AND json_extract(d.value, '$.match') = 'habitat'
)
SELECT CAST(e.facet AS TEXT) AS facet, CAST(e.val AS TEXT) AS value,
    CAST(count(*) AS INTEGER) AS n,
    CAST(COALESCE(SUM(NOT EXISTS (SELECT 1 FROM json_each(COALESCE(NULLIF(CAST(sqlc.arg(facets) AS TEXT), ''), '[]')) AS f
      WHERE json_extract(f.value, '$.kind') = e.kind
        AND json_extract(f.value, '$.key') <> e.facet
        AND NOT EXISTS (SELECT 1 FROM json_each(f.value, '$.values') AS v WHERE CASE json_extract(f.value, '$.match')
          WHEN 'habitat' THEN EXISTS (SELECT 1 FROM monster_habitats AS h WHERE h.entry_id = e.id AND h.habitat = v.value)
          WHEN 'word' THEN instr(lower(COALESCE(json_extract(e.data_json, json_extract(f.value, '$.path')), '')), v.value) > 0
          ELSE EXISTS (SELECT 1 FROM json_each(e.data_json, json_extract(f.value, '$.path')) AS x WHERE lower(CAST(x.value AS TEXT)) = v.value)
        END))), 0) AS INTEGER) AS matched
FROM facet_rows AS e
GROUP BY e.facet, e.val
ORDER BY e.facet, e.val;

-- name: ListEntryHabitats :many
SELECT habitat FROM monster_habitats
WHERE entry_id = ?;

-- AddMonsterHabitat touches one row even when the habitat is already set,
-- so 0 rows means the entry is not a monster.
-- name: AddMonsterHabitat :execrows
INSERT INTO monster_habitats (entry_id, habitat)
SELECT id, CAST(sqlc.arg(habitat) AS TEXT) FROM compendium_entries
WHERE id = sqlc.arg(entry_id) AND kind = 'monster'
ON CONFLICT DO UPDATE SET habitat = excluded.habitat;

-- name: RemoveMonsterHabitat :exec
DELETE FROM monster_habitats
WHERE entry_id = ? AND habitat = ?;

-- SeedMonsterHabitats gives a monster habitats (a JSON array) only when it
-- has none, so the GM's own choices always win over a source's.
-- name: SeedMonsterHabitats :exec
INSERT INTO monster_habitats (entry_id, habitat)
SELECT e.id, j.value FROM compendium_entries AS e, json_each(CAST(sqlc.arg(habitats) AS TEXT)) AS j
WHERE e.id = sqlc.arg(entry_id) AND e.kind = 'monster'
  AND NOT EXISTS (SELECT 1 FROM monster_habitats AS h WHERE h.entry_id = e.id)
ON CONFLICT DO NOTHING;

-- FillHabitatsFromCopies gives every monster whose name contains filter and
-- that has no habitats those of its best copy (ListEntryCopies' order) that has some.
-- name: FillHabitatsFromCopies :execrows
INSERT INTO monster_habitats (entry_id, habitat)
SELECT e.id, h.habitat FROM compendium_entries AS e
JOIN monster_habitats AS h ON h.entry_id = (
    SELECT o.id FROM compendium_entries AS o
    JOIN compendium_sources AS s ON s.source_key = o.source_key
    WHERE o.kind = e.kind AND o.slug = e.slug AND o.id <> e.id
      AND EXISTS (SELECT 1 FROM monster_habitats AS x WHERE x.entry_id = o.id)
    ORDER BY o.scoped, s.priority, s.published DESC, o.id
    LIMIT 1)
WHERE e.kind = 'monster' AND instr(lower(e.name), lower(CAST(sqlc.arg(filter) AS TEXT))) > 0
  AND NOT EXISTS (SELECT 1 FROM monster_habitats AS y WHERE y.entry_id = e.id)
ON CONFLICT DO NOTHING;

-- name: AddHabitatByName :execrows
INSERT INTO monster_habitats (entry_id, habitat)
SELECT id, CAST(sqlc.arg(habitat) AS TEXT) FROM compendium_entries
WHERE kind = 'monster' AND instr(lower(name), lower(CAST(sqlc.arg(filter) AS TEXT))) > 0
ON CONFLICT DO NOTHING;

-- name: RemoveHabitatByName :execrows
DELETE FROM monster_habitats
WHERE habitat = CAST(sqlc.arg(habitat) AS TEXT) AND entry_id IN (
    SELECT id FROM compendium_entries
    WHERE kind = 'monster' AND instr(lower(name), lower(CAST(sqlc.arg(filter) AS TEXT))) > 0);

-- ListSourceRefUsers names, per source, the entities and combatants whose
-- compendium link points at one of its entries, for the delete and untick
-- checks; in campaign_id only, or everywhere for 0.
-- name: ListSourceRefUsers :many
SELECT DISTINCT e.source_key, n.name FROM (
    SELECT en.name, en.compendium_ref AS ref, en.campaign_id FROM entities AS en
    UNION ALL
    SELECT cb.name, cb.monster_ref, enc.campaign_id FROM combatants AS cb
    JOIN encounters AS enc ON enc.id = cb.encounter_id
) AS n
JOIN compendium_entries AS e ON e.id = n.ref
WHERE CAST(sqlc.arg(campaign_id) AS INTEGER) = 0 OR n.campaign_id = CAST(sqlc.arg(campaign_id) AS INTEGER)
ORDER BY e.source_key, n.name;

-- ListCampaignSources is the sources campaign_id allows (homebrew is implied).
-- name: ListCampaignSources :many
SELECT source_key FROM campaign_sources
WHERE campaign_id = ?;

-- AllowAllSources gives a new campaign every source there is.
-- name: AllowAllSources :exec
INSERT INTO campaign_sources (campaign_id, source_key)
SELECT CAST(sqlc.arg(campaign_id) AS INTEGER), source_key FROM compendium_sources
WHERE source_key <> 'homebrew'
ON CONFLICT DO NOTHING;

-- AllowCampaignSource ticks an imported source; 0 rows means no such source.
-- name: AllowCampaignSource :execrows
INSERT INTO campaign_sources (campaign_id, source_key)
SELECT CAST(sqlc.arg(campaign_id) AS INTEGER), s.source_key FROM compendium_sources AS s
WHERE s.source_key = CAST(sqlc.arg(source_key) AS TEXT) AND s.source_key <> 'homebrew'
ON CONFLICT DO UPDATE SET campaign_id = excluded.campaign_id;

-- name: DisallowCampaignSource :exec
DELETE FROM campaign_sources
WHERE campaign_id = ? AND source_key = ?;
