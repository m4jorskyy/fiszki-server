ALTER TABLE public.decks
    ADD COLUMN IF NOT EXISTS study_direction TEXT NOT NULL DEFAULT 'front_to_back';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'decks_study_direction_check'
          AND conrelid = 'public.decks'::regclass
    ) THEN
        ALTER TABLE public.decks
            ADD CONSTRAINT decks_study_direction_check
            CHECK (study_direction IN ('front_to_back', 'back_to_front', 'mixed'));
    END IF;
END$$;
