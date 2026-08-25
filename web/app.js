const CastFlow = {
  async request(path, options = {}) {
    const response = await fetch(path, {
      headers: { "Content-Type": "application/json", ...(options.headers || {}) },
      ...options,
    });
    const payload = await response.json();
    if (!response.ok) throw new Error(payload.error || `request failed: ${response.status}`);
    return payload;
  },
  text(id, value, kind = "") {
    const node = document.getElementById(id);
    node.className = kind;
    node.textContent = value;
  },
  short(value) {
    return value ? String(value).slice(0, 8) : "-";
  },
  escape(value) {
    const node = document.createElement("span");
    node.textContent = String(value ?? "");
    return node.innerHTML;
  },
};
