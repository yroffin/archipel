-- Une seule ligne : la partie en cours.
CREATE TABLE partie (
  id            INTEGER PRIMARY KEY CHECK (id = 1),
  format        INTEGER NOT NULL,
  monde         TEXT    NOT NULL CHECK (json_valid(monde)),
  enregistree_le TEXT   NOT NULL DEFAULT (datetime('now'))
) STRICT;
