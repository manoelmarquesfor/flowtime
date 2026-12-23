-- +goose Up
CREATE TABLE ponto_dia (
    colaborador_id UUID NOT NULL REFERENCES colaboradores(id),
    data TEXT NOT NULL,
    status VARCHAR(20),
    observacao VARCHAR(500),
    usuario_id UUID NOT NULL REFERENCES usuario(id),
    dt_alteracao TEXT NOT NULL,
    PRIMARY KEY (colaborador_id, data)
);
CREATE INDEX idx_ponto_dia_data ON ponto_dia(data);
CREATE INDEX idx_ponto_dia_usuario ON ponto_dia(usuario_id);

CREATE TABLE ponto_ajuste (
    id UUID PRIMARY KEY,
    colaborador_id UUID NOT NULL REFERENCES colaboradores(id),
    data TEXT NOT NULL,
    usuario_id UUID NOT NULL REFERENCES usuario(id),
    acao VARCHAR(20) NOT NULL,
    status_anterior VARCHAR(20),
    observacao_anterior VARCHAR(500),
    status_novo VARCHAR(20),
    observacao_novo VARCHAR(500),
    dt_alteracao TEXT NOT NULL
);
CREATE INDEX idx_ponto_ajuste_dia ON ponto_ajuste(colaborador_id, data);
CREATE INDEX idx_ponto_ajuste_usuario ON ponto_ajuste(usuario_id);
-- +goose Down
DROP TABLE ponto_ajuste;
DROP TABLE ponto_dia;
