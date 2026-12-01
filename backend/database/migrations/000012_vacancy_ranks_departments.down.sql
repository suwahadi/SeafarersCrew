ALTER TABLE vacancies
    ADD COLUMN rank_id uuid REFERENCES ranks (id),
    ADD COLUMN department text CHECK (department IN ('deck', 'engine', 'catering_other'));

UPDATE vacancies v SET rank_id = (
    SELECT vr.rank_id FROM vacancy_ranks vr WHERE vr.vacancy_id = v.id ORDER BY vr.position LIMIT 1
);

UPDATE vacancies SET department = departments[1] WHERE cardinality(departments) > 0;

CREATE INDEX vacancies_rank_id_idx ON vacancies (rank_id);

DROP INDEX vacancies_departments_idx;
ALTER TABLE vacancies DROP COLUMN departments;
DROP TABLE vacancy_ranks;
