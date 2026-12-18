function lanOrigin(input) {
  if (typeof input !== "string") return "";
  const match =
    /^(?:(https?):\/\/)?(\d{1,3}(?:\.\d{1,3}){3})(?::([1-9]\d{0,4}))?\/?$/i.exec(
      input.trim(),
    );
  if (!match) return "";
  const [, scheme, ip, port] = match;
  const parts = ip.split(".").map(Number);
  const [a, b] = parts;
  if (
    parts.join(".") !== ip ||
    parts.some((v) => v > 255) ||
    Number(port) > 65535
  )
    return "";
  if (!(
    a === 10 ||
    (a === 192 && b === 168) ||
    (a === 172 && b >= 16 && b <= 31) ||
    (ip === "127.0.0.1" && location.hostname === ip)
  ))
    return "";
  const proto =
    scheme?.toLowerCase() ||
    (port === "8443"
      ? "https"
      : port === "8080"
        ? "http"
        : location.protocol.slice(0, -1));
  const base = proto + "://" + ip;
  if (scheme && !port) return base;
  return new URL(base + ":" + (port || (proto === "https" ? 8443 : 8080)))
    .origin;
}

function setupHosts() {
  const dialog = $("#hosts"),
    name = $("#nickname"),
    address = $("#address"),
    hint = $("#hostHint"),
    current = location.origin;
  const saved = new Map();
  try {
    for (const [url, label] of JSON.parse(localStorage.padHosts || "[]")) {
      if (lanOrigin(url) === url && typeof label === "string")
        saved.set(url, label.slice(0, 18));
    }
  } catch {}
  let editing = "",
    back = "";
  if (location.hash.startsWith("#from=")) {
    back = lanOrigin(
      new URLSearchParams(location.hash.slice(1)).get("from") || "",
    );
    history.replaceState(null, "", location.pathname);
  }
  function edit(url = "") {
    editing = url;
    address.value = url;
    address.disabled = url === current;
    name.value = saved.get(url) || "";
    $("#saveHost").textContent = url ? "更新电脑" : "保存电脑";
    hint.textContent = "省略协议时，8080 使用 HTTP，8443 使用 HTTPS。";
  }
  function persist() {
    try {
      localStorage.padHosts = JSON.stringify([...saved]);
    } catch {
      hint.textContent = "保存失败，仅本页有效";
    }
    render();
  }
  function render() {
    $("#computers").textContent =
      (saved.get(current) || location.hostname) + " ▾";
    $("#here").textContent = "当前连接地址 " + current;
    const list = $("#hostList");
    list.replaceChildren();
    for (const url of new Set([current, ...saved.keys(), back])) {
      if (!url) continue;
      const row = document.createElement("div");
      row.className = "row";
      function button(title, click) {
        const b = document.createElement("button");
        b.textContent = title;
        b.onclick = click;
        row.append(b);
        return b;
      }
      const label =
        saved.get(url) ||
        (url === current ? "本机" : url === back ? "返回地址" : "切换电脑");
      const target = button((url === current ? "● " : "") + label, () => {
        if (url === current) return edit(url);
        dialog.close();
        suspend();
        clearConnection();
        location.assign(url + "/#from=" + encodeURIComponent(current));
      });
      const line = document.createElement("small");
      line.textContent = url;
      target.append(line);
      button("编辑", () => edit(url));
      if (url !== current || saved.has(url))
        button("删除", () => {
          saved.delete(url);
          if (url === back) back = "";
          edit();
          persist();
        });
      list.append(row);
    }
  }
  $("#computers").onclick = () => {
    suspend();
    edit();
    render();
    dialog.showModal();
  };
  $("#doneHosts").onclick = () => dialog.close();
  $("#resetHost").onclick = () => edit();
  $("#saveHost").onclick = () => {
    const url = lanOrigin(address.value);
    if (!url) {
      hint.textContent = "请输入局域网 IPv4 地址和端口，不含路径或配对码";
      return;
    }
    if (editing && editing !== url) {
      saved.delete(editing);
      if (back === editing) back = "";
    }
    saved.set(url, name.value.trim());
    edit();
    persist();
  };
  render();
}

function createRemote(os) {
  setupHosts();
  const mac = os === "darwin",
    chord = (key, mods = 0) => emit("chord", mods, 0, key);
  const laser = $("#laser");
  function markLaser(on) {
    laser.setAttribute("aria-pressed", String(on));
    laser.textContent = on ? "恢复箭头" : "激光笔";
  }
  $("#firstSlide").onclick = () => {
    markLaser(false);
    mac ? chord("Enter", 12) : chord("F5");
  };
  $("#currentSlide").onclick = () => {
    markLaser(false);
    mac ? chord("Enter", 8) : chord("F5", 4);
  };
  laser.onclick = () => {
    const on = laser.getAttribute("aria-pressed") !== "true";
    chord(on ? "L" : "A", mac ? 8 : 1);
    markLaser(on);
  };
  $('#slides [data-key="esc"]').addEventListener("click", () =>
    markLaser(false),
  );
  $("#black").onclick = () => chord("B");
  $("#white").onclick = () => chord("W");

  const seek = $("#seek"),
    cover = $("#cover"),
    video = $("#videoMode");
  let web = false,
    info = {},
    updated = 0,
    request = null,
    interval,
    dragging = false,
    queued = "";
  function time(value) {
    const t = Math.floor(value);
    return Math.floor(t / 60) + ":" + String(t % 60).padStart(2, "0");
  }
  function draw() {
    if (!info.Duration || dragging || document.hidden) return;
    const t = Math.min(
      info.Duration,
      info.Position + (info.Playing ? (performance.now() - updated) / 1000 : 0),
    );
    seek.value = t;
    $("#position").textContent = time(t);
  }
  function display(m, error = false) {
    info = m;
    updated = performance.now();
    $("#song").textContent = web ? "网页视频" : m.Title || "系统媒体";
    $("#artist").textContent = web
      ? "先聚焦视频 · J / L 快退快进 · F 全屏"
      : m.Title
        ? [m.Playing ? "播放中" : "已暂停", m.Artist]
            .filter(Boolean)
            .join(" · ")
        : error
          ? "暂时无法读取 · 可用系统媒体键"
          : "暂无曲目信息 · 可用系统媒体键";
    cover.hidden = !m.Cover;
    if (m.Cover) cover.src = "data:image/jpeg;base64," + m.Cover;
    else cover.removeAttribute("src");
    $("#timeline").hidden = !(m.Duration > 0);
    $("#rewind").disabled = $("#forward").disabled = !web && !m.Seekable;
    seek.disabled = !m.Seekable;
    if (m.Duration) {
      seek.max = Math.floor(m.Duration);
      $("#duration").textContent = time(m.Duration);
      draw();
    }
  }
  cover.onerror = () => (cover.hidden = true);
  async function refresh(cmd = "") {
    if (!token || web || document.hidden || $("#mediaPanel").hidden || dragging)
      return;
    if (request) {
      if (cmd) queued = cmd;
      return;
    }
    const ctrl = (request = new AbortController()),
      session = token;
    const timeout = setTimeout(() => ctrl.abort(), 5000);
    try {
      const response = await fetch("/media", {
        method: "POST",
        body: cmd,
        headers: { Authorization: "Bearer " + session },
        signal: ctrl.signal,
      });
      if (!response.ok) throw Error();
      const m = await response.json();
      if (request === ctrl && session === token && !dragging) {
        if (cmd && m.Title === info.Title) m.Cover = info.Cover;
        display(m);
      }
    } catch {
      if (request === ctrl && !dragging) display({}, true);
    } finally {
      clearTimeout(timeout);
      if (request === ctrl) {
        request = null;
        if (queued) {
          const next = queued;
          queued = "";
          refresh(next);
        }
      }
    }
  }
  function stop() {
    clearInterval(interval);
    request?.abort();
    request = null;
    queued = "";
    dragging = false;
  }
  function start() {
    stop();
    display({});
    if (web || document.hidden) return;
    refresh();
    let tick = 0;
    interval = setInterval(() => {
      draw();
      if (++tick % 5 === 0) refresh();
    }, 1000);
  }
  video.onclick = () => {
    web = !web;
    video.setAttribute("aria-pressed", String(web));
    start();
  };
  $("#rewind").onclick = () => (web ? chord("J") : refresh("-10"));
  $("#forward").onclick = () => (web ? chord("L") : refresh("+10"));
  $("#fullscreen").onclick = () =>
    web ? chord("F") : mac ? chord("F", 9) : chord("F11");
  seek.oninput = () => {
    dragging = true;
    $("#position").textContent = time(seek.value);
  };
  seek.onchange = () => {
    dragging = false;
    refresh(seek.value);
  };
  seek.onpointercancel = () => {
    dragging = false;
    draw();
  };
  document.addEventListener("visibilitychange", () => {
    if (document.hidden) stop();
    else if (!$("#mediaPanel").hidden) start();
  });
  return (name) => {
    if (name === "mediaPanel") start();
    else {
      stop();
      display({});
    }
  };
}
