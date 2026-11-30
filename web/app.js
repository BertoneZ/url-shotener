const STORAGE_KEY = "url_shortener_history_v1";

// Tabs
const tabShorten = document.getElementById("tab-shorten");
const tabQr = document.getElementById("tab-qr");
const panelShorten = document.getElementById("panel-shorten");
const panelQr = document.getElementById("panel-qr");

// Pestaña 1: Acortar enlace
const shortenForm = document.getElementById("shorten-form");
const urlInput = document.getElementById("original-url");
const submitBtn = document.getElementById("submit-btn");
const shortenError = document.getElementById("shorten-error");
const resultBox = document.getElementById("result-box");
const shortUrlLink = document.getElementById("short-url-link");
const copyBtn = document.getElementById("copy-btn");
const resultQrBtn = document.getElementById("result-qr-btn");
const openBtn = document.getElementById("open-btn");

// Pestaña 2: Generar QR directo
const qrForm = document.getElementById("qr-form");
const qrUrlInput = document.getElementById("qr-url-input");
const qrError = document.getElementById("qr-error");
const directQrResult = document.getElementById("direct-qr-result");
const directQrImg = document.getElementById("direct-qr-img");
const directQrLabel = document.getElementById("direct-qr-label");
const directQrDownload = document.getElementById("direct-qr-download");

// Historial y Modal QR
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
let activeTab = "shorten";

function switchTab(tab) {
  activeTab = tab;
  const isShorten = tab === "shorten";

  tabShorten.classList.toggle("active", isShorten);
  tabShorten.setAttribute("aria-selected", String(isShorten));
  tabQr.classList.toggle("active", !isShorten);
  tabQr.setAttribute("aria-selected", String(!isShorten));

  panelShorten.classList.toggle("hidden", !isShorten);
  panelQr.classList.toggle("hidden", isShorten);

  renderHistory();
}

tabShorten.addEventListener("click", () => switchTab("shorten"));
tabQr.addEventListener("click", () => switchTab("qr"));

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

function showAlert(el, msg) {
  el.textContent = msg;
  el.classList.remove("hidden");
}

function hideAlert(el) {
  el.classList.add("hidden");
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
    showAlert(shortenError, "No se pudo copiar automáticamente, seleccioná el enlace manualmente.");
  }
}

function renderHistory() {
  const items = loadHistory();
  if (activeTab !== "shorten" || items.length === 0) {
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

// Formulario 1: Acortar enlace
shortenForm.addEventListener("submit", async (e) => {
  e.preventDefault();
  hideAlert(shortenError);

  const originalURL = normalizeURL(urlInput.value);
  if (!originalURL) {
    showAlert(shortenError, "Ingresá una URL para acortar.");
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
      showAlert(shortenError, data.error || "No se pudo acortar el enlace.");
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
    showAlert(shortenError, "Error de conexión con el servidor.");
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

// Formulario 2: Generar QR directo para cualquier URL
qrForm.addEventListener("submit", async (e) => {
  e.preventDefault();
  hideAlert(qrError);

  const targetURL = normalizeURL(qrUrlInput.value);
  if (!targetURL) {
    showAlert(qrError, "Ingresá un enlace para generar su código QR.");
    return;
  }
  qrUrlInput.value = targetURL;

  const encodedURL = encodeURIComponent(targetURL);
  const qrEndpoint = `/api/v1/qr?url=${encodedURL}`;

  try {
    const check = await fetch(qrEndpoint);
    if (!check.ok) {
      const errData = await check.json().catch(() => ({}));
      showAlert(qrError, errData.error || "La URL ingresada no es válida.");
      directQrResult.classList.add("hidden");
      return;
    }

    const blob = await check.blob();
    if (directQrImg.dataset.blobUrl) {
      URL.revokeObjectURL(directQrImg.dataset.blobUrl);
    }
    const objectURL = URL.createObjectURL(blob);
    directQrImg.dataset.blobUrl = objectURL;
    directQrImg.src = objectURL;
    directQrLabel.textContent = targetURL;
    directQrDownload.href = `${qrEndpoint}&download=1`;
    directQrResult.classList.remove("hidden");
  } catch {
    showAlert(qrError, "Error al generar el código QR.");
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
