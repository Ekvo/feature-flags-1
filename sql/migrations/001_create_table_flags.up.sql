-- Создаём таблицу flags
CREATE TABLE IF NOT EXISTS public.flags (
                                            flag_name      TEXT                        NOT NULL,
                                            enable         BOOLEAN                     NOT NULL,
                                            data           JSONB                       NOT NULL,
                                            default_data   JSONB                       NOT NULL,
                                            active_from    TIMESTAMP WITHOUT TIME ZONE NOT NULL,
                                            created_user   TEXT                        NOT NULL,
                                            created_at     TIMESTAMP WITHOUT TIME ZONE NOT NULL,
                                            updated_at     TIMESTAMP WITHOUT TIME ZONE NOT NULL,

    -- Первичный ключ
                                            CONSTRAINT flags_pkey PRIMARY KEY (flag_name),

    -- Уникальность по flag_name (избыточно с PK, но указано в дампе)
    CONSTRAINT uniq_flags_flag_name UNIQUE (flag_name)
    );