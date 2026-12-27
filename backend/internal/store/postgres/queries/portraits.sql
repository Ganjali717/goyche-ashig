-- Portraits of ashiqs (00036).

-- name: PortraitSources :many
-- The picture of every ashiq: the editors' own, otherwise the free gallery
-- pictures of that ashiq.
SELECT a.id AS ashiq_id, i.slug, a.display_name, i.image, (i.image->>'mediaId')::text AS source_id
FROM ashiqs a JOIN items i ON i.kind = 'ashiq' AND i.id = a.id
WHERE i.workflow <> 'archived' AND i.image->>'mediaId' IS NOT NULL
UNION ALL
SELECT a.id, i.slug, a.display_name, NULL::jsonb, g.id
FROM ashiqs a JOIN items i ON i.kind = 'ashiq' AND i.id = a.id
JOIN images g ON g.subject = a.id JOIN items gi ON gi.kind = 'image' AND gi.id = g.id
WHERE i.workflow <> 'archived' AND i.image->>'mediaId' IS NULL AND gi.workflow <> 'archived'
ORDER BY 2, 5;

-- name: AshiqNames :many
SELECT a.id, i.slug, a.display_name FROM ashiqs a JOIN items i ON i.kind = 'ashiq' AND i.id = a.id
WHERE i.workflow <> 'archived' ORDER BY i.sort_key, a.id;

-- name: PortraitOriginals :many
-- Rights and the file a portrait is cut from: the original of a media item
-- (masters), the published copy of a gallery picture (its address).
SELECT i.id, i.rights, coalesce(f.bucket, '')::text AS bucket, coalesce(f.object_key, '')::text AS object_key, ''::text AS url
FROM items i JOIN media_files f ON f.media_id = i.id AND f.role = 'original'
WHERE i.kind = 'media' AND i.workflow <> 'archived' AND i.id = ANY(@ids::text[])
UNION ALL
SELECT i.id, i.rights, '', '', g.url
FROM items i JOIN images g ON g.kind = i.kind AND g.id = i.id
WHERE i.kind = 'image' AND i.workflow <> 'archived' AND i.id = ANY(@ids::text[]);

-- name: Portraits :many
SELECT source_id, tag, focus, crop, status, error, face, width, height, bucket, files, updated_at FROM portraits
WHERE @every::boolean OR source_id = ANY(@ids::text[])
ORDER BY source_id, updated_at DESC, tag;

-- name: QueuePortrait :execrows
-- The files of the last run stay until the new ones are there.
INSERT INTO portraits (source_id, tag, focus, crop) VALUES (@source_id, @tag, sqlc.narg(focus), sqlc.narg(crop))
ON CONFLICT (source_id, tag) DO UPDATE SET status = 'queued', error = NULL, updated_at = now()
WHERE portraits.status IN ('ready', 'failed');

-- name: ClaimPortrait :one
-- The oldest queued one, or one whose worker was killed half an hour ago.
UPDATE portraits p SET status = 'processing', updated_at = now()
FROM (
    SELECT source_id, tag FROM portraits
    WHERE status = 'queued' OR (status = 'processing' AND updated_at < now() - interval '30 minutes')
    ORDER BY updated_at FOR UPDATE SKIP LOCKED LIMIT 1
) n WHERE p.source_id = n.source_id AND p.tag = n.tag
RETURNING p.source_id, p.tag, p.focus, p.crop;

-- name: SavePortrait :exec
UPDATE portraits SET status = 'ready', error = NULL, face = sqlc.narg(face), width = @width, height = @height, bucket = @bucket, files = @files, updated_at = now()
WHERE source_id = @source_id AND tag = @tag;

-- name: FailPortrait :exec
UPDATE portraits SET status = @status, error = sqlc.narg(error), updated_at = now() WHERE source_id = @source_id AND tag = @tag;

-- name: DeletePortrait :exec
DELETE FROM portraits WHERE source_id = @source_id AND tag = @tag;
