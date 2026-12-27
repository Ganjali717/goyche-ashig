-- +goose Up
-- The portraits of ashiqs for visitors (Ganjali 27.12): 4:5 frames cut by the
-- media worker from a picture of the library or of the gallery. One row for a
-- picture and a frame (tag); the files can always be made again, so nothing
-- else refers to this table, and a row stays until its files are deleted.
CREATE TABLE portraits (
    source_id  text COLLATE "C" NOT NULL,   -- media item or gallery picture
    tag        text NOT NULL CHECK (tag ~ '^[0-9a-f]{8}$'),
    focus      jsonb,                       -- what the editor chose, NULL = the worker does
    crop       jsonb,
    status     text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'processing', 'ready', 'failed')),
    error      text,
    face       jsonb,                       -- found face, NULL = none (or not looked yet)
    width      integer,                     -- of the picture the frame was cut from
    height     integer,
    bucket     text,
    files      jsonb NOT NULL DEFAULT '[]', -- [{key, mime, width, height, bytes}]
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (source_id, tag)
);

-- +goose Down
DROP TABLE portraits;
