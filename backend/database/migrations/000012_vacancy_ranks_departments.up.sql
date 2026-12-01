CREATE TABLE vacancy_ranks (
    vacancy_id uuid NOT NULL REFERENCES vacancies (id) ON DELETE CASCADE,
    rank_id uuid NOT NULL REFERENCES ranks (id),
    position smallint NOT NULL,
    PRIMARY KEY (vacancy_id, rank_id)
);

CREATE INDEX vacancy_ranks_rank_id_idx ON vacancy_ranks (rank_id);

INSERT INTO vacancy_ranks (vacancy_id, rank_id, position)
SELECT id, rank_id, 1 FROM vacancies WHERE rank_id IS NOT NULL;

ALTER TABLE vacancies ADD COLUMN departments text[] NOT NULL DEFAULT '{}'
    CHECK (departments <@ ARRAY['deck', 'engine', 'catering_other']::text[]);

UPDATE vacancies SET departments = ARRAY[department] WHERE department IS NOT NULL;

CREATE INDEX vacancies_departments_idx ON vacancies USING gin (departments);

DROP INDEX vacancies_rank_id_idx;
ALTER TABLE vacancies DROP COLUMN rank_id, DROP COLUMN department;
