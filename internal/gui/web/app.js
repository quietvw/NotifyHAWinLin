"use strict";

const token = document.querySelector('meta[name="api-token"]').content;
const form = document.querySelector("#config-form");
const notice = document.querySelector("#notice");
const headers = { "X-NotifyHAWinLin-Token": token };

async function request(path, options = {}) {
  const response = await fetch(path, {
    ...options,
    headers: { ...headers, ...(options.headers || {}) },
    cache: "no-store",
  });
  const contentType = response.headers.get("content-type") || "";
  const result = contentType.includes("application/json")
    ? await response.json()
    : await response.text();
  if (!response.ok) {
    throw new Error(result.error || result || `Request failed (${response.status})`);
  }
  return result;
}

function showNotice(message, isError = false) {
  notice.textContent = message;
  notice.classList.toggle("error", isError);
}

async function loadConfig() {
  const config = await request("/api/config");
  for (const [key, value] of Object.entries(config)) {
    const field = form.elements.namedItem(key);
    if (!field) continue;
    if (field.type === "checkbox") field.checked = Boolean(value);
    else field.value = value ?? "";
  }
  if (!form.elements.broker_port.value) form.elements.broker_port.value = "1883";
}

async function loadStatus() {
  try {
    const result = await request("/api/status");
    const state = document.querySelector("#service-status");
    state.textContent = result.state;
    document.querySelector("#status-dot").classList.toggle("running", result.state === "running");
  } catch (error) {
    showNotice(error.message, true);
  }
}

async function loadLogs() {
  try {
    document.querySelector("#logs").textContent = await request("/api/logs");
  } catch (error) {
    document.querySelector("#logs").textContent = error.message;
  }
}

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  const config = Object.fromEntries(new FormData(form).entries());
  config.broker_port = Number(config.broker_port || 0);
  config.tls = form.elements.tls.checked;
  try {
    const result = await request("/api/config", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(config),
    });
    showNotice(result.message);
    await loadStatus();
    await loadLogs();
  } catch (error) {
    showNotice(error.message, true);
  }
});

for (const action of ["start", "stop", "restart"]) {
  document.querySelector(`#${action}-service`).addEventListener("click", async () => {
    try {
      const result = await request(`/api/${action}`, { method: "POST" });
      showNotice(result.message);
      await loadStatus();
      await loadLogs();
    } catch (error) {
      showNotice(error.message, true);
    }
  });
}

document.querySelector("#refresh-logs").addEventListener("click", loadLogs);
loadConfig().catch((error) => showNotice(error.message, true));
loadStatus();
loadLogs();
setInterval(loadStatus, 5000);
