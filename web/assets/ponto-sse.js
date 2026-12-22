// Recebe, por SSE (Server-Sent Events), os eventos das telas de ponto.
// O servidor envia três eventos (ver internal/ponto/eventos.go):
//   entidade: {"nome", "imagem", "data_hora"}  batida registrada
//   detail:   {"detail"}                       aviso ou erro
//   clear:    {}                               limpa a tela
// O EventSource reconecta sozinho quando a conexão cai.

const IMGS_PATH = "/imgs/";
const DEFAULT_IMAGE = "/assets/default.svg";
const URL_EVENTOS = "/api/ponto/eventos";

function normalizeImageUrl(rawImage) {
    if (!rawImage) return DEFAULT_IMAGE;
    const value = rawImage.trim();
    const isAbsolute = value.startsWith("http") || value.startsWith("data:") || value.startsWith("blob:");
    if (isAbsolute || value.startsWith(IMGS_PATH)) return value;
    if (/^\/?[\w.-]+\.(jpg|jpeg|png|gif|webp)$/i.test(value)) {
        return `${IMGS_PATH}${value.replace(/^\//, '')}`;
    }
    return value;
}

class PontoEventos {
    constructor(callbacks, options = {}) {
        this.callbacks = callbacks; // { onStatus, onEntidade, onClear }
        this.silent = options.silent || false; // silencia os avisos quando a tela já recebe o retorno pela API (ponto por matrícula)
        this.conectado = false;
        this.connect();
    }

    connect() {
        this.source = new EventSource(URL_EVENTOS);

        this.source.onopen = () => {
            this.conectado = true;
            this.callbacks.onStatus("Aguardando batida...", true);
        };

        this.source.onerror = () => {
            this.callbacks.onStatus("Conexão perdida. Reconectando...", false);
            // Avisa uma vez por queda, não a cada tentativa de reconexão.
            if (this.conectado) {
                this.conectado = false;
                showToast("Conexão com o servidor perdida", "warning");
            }
        };

        this.source.addEventListener("clear", () => this.callbacks.onClear());

        this.source.addEventListener("detail", (event) => {
            const msg = this.ler(event);
            if (msg && !this.silent) {
                showToast(msg.detail || "Erro desconhecido informado pelo servidor.", "error");
            }
        });

        this.source.addEventListener("entidade", (event) => {
            const msg = this.ler(event);
            if (!msg) return;
            msg.imagem = normalizeImageUrl(msg.imagem);
            this.callbacks.onEntidade(msg);
        });
    }

    ler(event) {
        try {
            return JSON.parse(event.data);
        } catch {
            showToast("Erro ao processar dados do servidor.", "error");
            return null;
        }
    }
}
