const toastContainer = document.createElement('div');
toastContainer.id = 'toast-container';
document.body.appendChild(toastContainer);

function showToast(message, type = 'info') {
    const toast = document.createElement('div');
    toast.className = `toast ${type}`;

    // textContent: a mensagem pode trazer texto do servidor e nunca deve virar HTML.
    const texto = document.createElement('span');
    texto.textContent = message;

    const fechar = document.createElement('span');
    fechar.textContent = '✕';
    fechar.style.cssText = 'cursor:pointer; margin-left:15px; opacity:0.7';
    fechar.addEventListener('click', () => toast.remove());

    toast.append(texto, fechar);
    toastContainer.appendChild(toast);
    setTimeout(() => {
        toast.style.animation = 'fadeOutToast 0.3s ease forwards';
        setTimeout(() => toast.remove(), 300);
    }, 2000);
}

async function apiFetch(url, options = {}) {

    try {
        const response = await rawFetch(url, {
            headers: {
                'Content-Type': 'application/json',
                ...options.headers
            },
            ...options
        });
        const data = await response.json().catch(() => ({}));

        if (response.ok) {
            return data;
        }

        if (response.status === 401) {
            showToast("Sessão expirada. Redirecionando para login...", 'error');
            window.location.href = "/login";
            return;
        }

        throw new Error(data.detail || `Erro HTTP ${response.status}`);

    } catch (error) {
        showToast(error.message, 'error');
        throw error;
    }
}


async function rawFetch(url, options = {}) {
    return fetch("/api" + url, {
        credentials: "include",
        ...options
    });
}

async function checkAuth() {
    try {
        const res = await rawFetch("/auth/me");

        if (!res.ok) {
            window.location.href = "/login";
            return;
        }

        document.body.style.display = "block";

    } catch {
        window.location.href = "/login";
    }
}

async function getUsuarioLogado() {
    const res = await rawFetch("/usuario/perfil");
    if (!res.ok) return null;
    return res.json();
}

function perfilIsAdmin(usuario) {
    return usuario?.perfil === "ADMIN" || usuario?.perfil === "MASTER";
}

async function exigirAdmin() {
    const usuario = await getUsuarioLogado();

    if (!usuario) {
        window.location.href = "/login";
        return null;
    }

    if (!perfilIsAdmin(usuario)) {
        window.location.href = "/menu";
        return null;
    }

    return usuario;
}

function adicionarContadores(raiz = document) {
    raiz.querySelectorAll("input[maxlength], textarea[maxlength]").forEach(campo => {
        if (campo.dataset.contador) return;
        campo.dataset.contador = "1";

        const contador = document.createElement("small");
        contador.className = "contador";
        campo.insertAdjacentElement("afterend", contador);

        const atualizar = () => {
            const usados = campo.value.length;
            contador.textContent = `${usados}/${campo.maxLength}`;
            contador.classList.toggle("no-limite", usados >= campo.maxLength);
        };

        campo.addEventListener("input", atualizar);
        campo.form?.addEventListener("reset", () => setTimeout(atualizar));
        atualizar();
    });
}

// Campo obrigatório só com espaços conta como vazio, como no back.
function camposValidos(form) {
    return [...form.elements].every(campo => {
        if (!campo.willValidate) return true;
        if (campo.required && campo.type !== "file" && typeof campo.value === "string" && campo.value.trim() === "") {
            return false;
        }
        return campo.checkValidity();
    });
}

// Mantém os botões de envio do form desativados enquanto faltar um campo obrigatório ou durante o envio.
// regraExtra cobre o que os atributos do HTML não expressam. Depois de preencher campos por código,
// chame form.atualizarEnvio(), porque isso não dispara eventos.
function exigirCamposObrigatorios(form, regraExtra = () => true) {
    const botoes = form.querySelectorAll("button[type='submit']");

    const atualizar = () => {
        const valido = camposValidos(form) && regraExtra();
        botoes.forEach(botao => {
            botao.disabled = form.dataset.enviando === "true" || !valido;
            botao.title = valido ? "" : "Preencha os campos obrigatórios";
        });
    };

    form.atualizarEnvio = atualizar;
    form.addEventListener("input", atualizar);
    form.addEventListener("change", atualizar);
    form.addEventListener("reset", () => setTimeout(atualizar));
    atualizar();
}

function marcarEnviando(form, enviando) {
    if (enviando) {
        form.dataset.enviando = "true";
    } else {
        delete form.dataset.enviando;
    }
    form.atualizarEnvio?.();
}

// Use em todo dado vindo da API que entra em HTML montado como texto (innerHTML),
// para que um nome como "<img onerror=...>" apareça como texto em vez de executar.
function escaparHtml(valor) {
    const entidades = { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" };
    return String(valor ?? "").replace(/[&<>"']/g, c => entidades[c]);
}

function aplicarTooltips(raiz = document) {
    raiz.querySelectorAll(".truncar").forEach(el => {
        el.title = el.textContent.trim();
    });
}
