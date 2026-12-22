// Container de Toasts injetado dinamicamente
const toastContainer = document.createElement('div');
toastContainer.id = 'toast-container';
document.body.appendChild(toastContainer);

function showToast(message, type = 'info') {
    const toast = document.createElement('div');
    toast.className = `toast ${type}`;
    toast.innerHTML = `
        <span>${message}</span>
        <span style="cursor:pointer; margin-left:15px; opacity:0.7" onclick="this.parentElement.remove()">✕</span>
    `;
    toastContainer.appendChild(toast);
    setTimeout(() => {
        toast.style.animation = 'fadeOutToast 0.3s ease forwards';
        setTimeout(() => toast.remove(), 300);
    }, 2000);
}

// Wrapper padronizado para Fetch (reduz repetição nos forms)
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

// Usuário logado ({ id, nome, email, perfil, ativo }) ou null se não houver sessão válida.
async function getUsuarioLogado() {
    const res = await rawFetch("/usuario/perfil");
    if (!res.ok) return null;
    return res.json();
}

function perfilIsAdmin(usuario) {
    return usuario?.perfil === "ADMIN" || usuario?.perfil === "MASTER";
}

// Telas só de ADMIN e MASTER: sem sessão vai para o login; USER volta para a tela inicial.
async function exigirAdmin() {
    const usuario = await getUsuarioLogado();

    if (!usuario) {
        window.location.href = "/login";
        return null;
    }

    if (!perfilIsAdmin(usuario)) {
        window.location.href = "/";
        return null;
    }

    return usuario;
}

// Mostra "usados/limite" abaixo de cada campo com maxlength, para o limite ficar visível.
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

// Elementos com a classe "truncar" mostram o texto completo no tooltip.
function aplicarTooltips(raiz = document) {
    raiz.querySelectorAll(".truncar").forEach(el => {
        el.title = el.textContent.trim();
    });
}
