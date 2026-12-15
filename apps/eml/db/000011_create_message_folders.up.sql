CREATE TABLE IF NOT EXISTS message_folders (
    message_id  uuid NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
    folder_id   uuid NOT NULL REFERENCES folders (id) ON DELETE CASCADE,
    uid         text,
    PRIMARY KEY (message_id, folder_id)
);

CREATE INDEX IF NOT EXISTS message_folders_folder_id_idx ON message_folders (folder_id);
