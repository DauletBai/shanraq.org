-- +goose Up
ALTER TABLE article_series DROP CONSTRAINT article_series_code_lang_chk;
ALTER TABLE article_series ADD CONSTRAINT article_series_code_lang_chk
    CHECK (code_lang IN ('go', 'python', 'sql', 'rust', 'shell', 'math', 'informatics', 'kazakh', 'english'));

-- +goose Down
ALTER TABLE article_series DROP CONSTRAINT article_series_code_lang_chk;
ALTER TABLE article_series ADD CONSTRAINT article_series_code_lang_chk
    CHECK (code_lang IN ('go', 'python', 'sql', 'rust', 'shell', 'math', 'informatics', 'kazakh'));
