const STORAGE_KEY = "url_shortener_history_v1";

const form = document.getElementById("shorten-form");
const urlInput = document.getElementById("original-url");
const submitBtn = document.getElementById("submit-btn");
const errorBox = document.getElementById("error-box");
const resultBox = document.getElementById("result-box");
const shortUrlLink = document.getElementById("short-url-link");
const copyBtn = document.getElementById("copy-btn");
const resultQrBtn = document.getElementById("result-qr-btn");
const openBtn = document.getElementById("open-btn");

const historySection = document.getElementById("history-section");
const historyList = document.getElementById("history-list");
const refreshStatsBtn = document.getElementById("refresh-stats-btn");
const clearHistoryBtn = document.getElementById("clear-history-btn");

const qrModal = document.getElementById("qr-modal");
const closeModalBtn = document.getElementById("close-modal-btn");
const modalQrImg = document.getElementById("modal-qr-img");
const modalShortUrl = document.getElementById("modal-short-url");
const modalDownloadBtn = document.getElementById("modal-download-btn");

let lastCreatedCode = "";

function normalizeURL(raw) {
  const trimmed = raw.trim();
  if (!trimmed) return "";
  if (!/^https?:\/\//i.test(trimmed)) {
    return "https://" + trimmed;
  }
  return trimmed;
}

function loadHistory() {
  try {
    return JSON.parse(localStorage.getItem(STORAGE_KEY) || "[]");
  } catch {
    return [];
  }
}

function saveHistory(items) {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(items.slice(0, 10)));
}

function showError(msg) {
  errorBox.textContent = msg;
  errorBox.classList.remove("hidden");
}

function hideError() {
  errorBox.classList.add("hidden");
}

function openQRModal(code, shortURL) {
  const encoded = encodeURIComponent(code);
  modalQrImg.src = `/api/v1/qr/${encoded}`;
  modalShortUrl.textContent = shortURL.replace(/^https?:\/\//, "");
  modalDownloadBtn.href = `/api/v1/qr/${encoded}?download=1`;
  qrModal.classList.remove("hidden");
}

function closeQRModal() {
  qrModal.classList.add("hidden");
}

async function copyToClipboard(text, btn) {
  try {
    await navigator.clipboard.writeText(text);
    const prev = btn.textContent;
    btn.textContent = "¡Copiado!";
    setTimeout(() => {
      btn.textContent = prev;
    }, 1600);
  } catch {
    showError("No se pudo copiar automáticamente, seleccioná el enlace manualmente.");
  }
}

function renderHistory() {
  const items = loadHistory();
  if (items.length === 0) {
    historySection.classList.add("hidden");
    return;
  }

  historySection.classList.remove("hidden");
  historyList.innerHTML = "";

  items.forEach((item) => {
    const row = document.createElement("div");
    row.className = "history-item";

    const info = document.createElement("div");
    info.className = "history-info";

    const shortA = document.createElement("a");
    shortA.className = "history-short";
    shortA.href = item.short_url;
    shortA.target = "_blank";
    shortA.rel = "noopener noreferrer";
    shortA.textContent = item.short_url.replace(/^https?:\/\//, "");

    const origP = document.createElement("p");
    origP.className = "history-original";
    origP.title = item.original_url;
    origP.textContent = item.original_url;

    info.appendChild(shortA);
    info.appendChild(origP);

    const meta = document.createElement("div");
    meta.className = "history-meta";

    const clicksSpan = document.createElement("span");
    clicksSpan.className = "clicks-pill";
    const clicks = item.clicks ?? 0;
    clicksSpan.textContent = `${clicks} ${clicks === 1 ? "clic" : "clics"}`;

    const qrBtn = document.createElement("button");
    qrBtn.type = "button";
    qrBtn.className = "btn-ghost";
    qrBtn.textContent = "QR";
    qrBtn.addEventListener("click", () => openQRModal(item.code, item.short_url));

    const itemCopyBtn = document.createElement("button");
    itemCopyBtn.type = "button";
    itemCopyBtn.className = "btn-ghost";
    itemCopyBtn.textContent = "Copiar";
    itemCopyBtn.addEventListener("click", () => copyToClipboard(item.short_url, itemCopyBtn));

    meta.appendChild(clicksSpan);
    meta.appendChild(qrBtn);
    meta.appendChild(itemCopyBtn);

    row.appendChild(info);
    row.appendChild(meta);
    historyList.appendChild(row);
  });
}

async function refreshAllStats() {
  const items = loadHistory();
  if (items.length === 0) return;

  await Promise.all(
    items.map(async (item) => {
      try {
        const res = await fetch(`/api/v1/stats/${encodeURIComponent(item.code)}`);
        if (res.ok) {
          const data = await res.json();
          item.clicks = data.clicks ?? 0;
        }
      } catch {
        // Ignorar fallos temporales de red
      }
    })
  );

  saveHistory(items);
  renderHistory();
}

form.addEventListener("submit", async (e) => {
  e.preventDefault();
  hideError();

  const originalURL = normalizeURL(urlInput.value);
  if (!originalURL) {
    showError("Ingresá una URL para acortar.");
    return;
  }
  urlInput.value = originalURL;

  submitBtn.disabled = true;
  submitBtn.textContent = "Acortando...";

  try {
    const res = await fetch("/api/v1/shorten", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ original_url: originalURL }),
    });

    const data = await res.json();
    if (!res.ok) {
      showError(data.error || "No se pudo acortar el enlace.");
      return;
    }

    lastCreatedCode = data.code;
    shortUrlLink.href = data.short_url;
    shortUrlLink.textContent = data.short_url;
    openBtn.href = data.short_url;
    resultBox.classList.remove("hidden");

    const items = loadHistory().filter((x) => x.code !== data.code);
    items.unshift({
      code: data.code,
      short_url: data.short_url,
      original_url: data.original_url,
      clicks: 0,
    });
    saveHistory(items);
    renderHistory();

    urlInput.value = "";
  } catch {
    showError("Error de conexión con el servidor.");
  } finally {
    submitBtn.disabled = false;
    submitBtn.textContent = "Acortar enlace";
  }
});

resultQrBtn.addEventListener("click", () => {
  if (lastCreatedCode) {
    openQRModal(lastCreatedCode, shortUrlLink.href);
  }
});

copyBtn.addEventListener("click", () => copyToClipboard(shortUrlLink.href, copyBtn));
refreshStatsBtn.addEventListener("click", refreshAllStats);
clearHistoryBtn.addEventListener("click", () => {
  localStorage.removeItem(STORAGE_KEY);
  renderHistory();
});

closeModalBtn.addEventListener("click", closeQRModal);
qrModal.addEventListener("click", (e) => {
  if (e.target === qrModal) closeQRModal();
});
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape") closeQRModal();
});

document.addEventListener("visibilitychange", () => {
  if (document.visibilityState === "visible") {
    refreshAllStats();
  }
});

renderHistory();
refreshAllStats();
