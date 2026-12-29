CREATE INDEX shirts_created_at_name_id_idx
    ON shirts (created_at DESC, name COLLATE "C" ASC, id COLLATE "C" ASC);
