-- +goose Up
CREATE TABLE batida (
    id UUID PRIMARY KEY,
    colaborador_id UUID NOT NULL REFERENCES colaboradores(id),
    data TEXT NOT NULL,
    data_hora TEXT NOT NULL,
    aparelho VARCHAR(50) NOT NULL
);
CREATE INDEX idx_batida_colaborador_data ON batida(colaborador_id, data);
CREATE INDEX idx_batida_data ON batida(data);
-- +goose Down
DROP TABLE batida;
