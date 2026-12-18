function initKeyboard({ os, send, session }) {
  const q = (s) => document.querySelector(s);
  const mac = os === "darwin";
  const mods = ["Ctrl", mac ? "Option" : "Alt", "Shift", mac ? "⌘ Cmd" : "Win"];
  const layouts = {
    abc: [
      "1234567890",
      "QWERTYUIOP",
      "ASDFGHJKL",
      ["Caps", ..."ZXCVBNM"],
      ["Tab", "Space", "Backspace", "Enter"],
    ],
    fn: [
      ["F1", "F2", "F3", "F4", "F5", "F6"],
      ["F7", "F8", "F9", "F10", "F11", "F12"],
      ["Esc", "Insert", "Home", "PageUp", "Delete"],
      ["Tab", "End", "PageDown", "Up", "Backspace"],
      ["Space", "Left", "Down", "Right", "Enter"],
    ],
    symbols: [
      [
        "Backquote",
        "Minus",
        "Equal",
        "BracketLeft",
        "BracketRight",
        "Backslash",
      ],
      ["Semicolon", "Quote", "Comma", "Period", "Slash"],
      "1234567890",
      ["Space", "Backspace", "Enter"],
    ],
    num: [
      ["NumLock", "NumDivide", "NumMultiply", "NumSubtract"],
      ["Num7", "Num8", "Num9", "NumAdd"],
      ["Num4", "Num5", "Num6", "Backspace"],
      ["Num1", "Num2", "Num3", "NumEnter"],
      ["Num0", "NumDecimal", "Left", "Right"],
    ],
  };
  if (!mac) layouts.symbols.push(["PrintScreen", "ScrollLock", "Pause"]);
  for (const rows of Object.values(layouts))
    for (let i = 0; i < rows.length; i++) rows[i] = Array.from(rows[i]);
  const keys = [
    ...new Set(
      Object.values(layouts)
        .flat(2)
        .filter((k) => k !== "Caps"),
    ),
  ];
  const names = {
    Backspace: "⌫",
    NumLock: mac ? "Clear" : "Num",
    Insert: mac ? "Help" : "Ins",
    Delete: "Del",
    NumEnter: "↵",
    NumDivide: "÷",
    NumMultiply: "×",
    NumAdd: "+",
    NumSubtract: "−",
    NumDecimal: ".",
    PageUp: "PgUp",
    PageDown: "PgDn",
    Space: "空格",
    Left: "←",
    Right: "→",
    Up: "↑",
    Down: "↓",
  };
  const symbols = {
    Backquote: "`~",
    Minus: "-_",
    Equal: "=+",
    BracketLeft: "[{",
    BracketRight: "]}",
    Backslash: "\\|",
    Semicolon: ";:",
    Quote: "'\"",
    Comma: ",<",
    Period: ".>",
    Slash: "/?",
  };
  function label(k, mask = 0) {
    const shift = !!(mask & 4);
    if (symbols[k]) return symbols[k][Number(shift)];
    if (/^\d$/.test(k) && shift) return ")!@#$%^&*("[Number(k)];
    return names[k] || k.replace(/^Num/, "");
  }
  function button(parent, name, click) {
    const b = document.createElement("button");
    b.type = "button";
    b.textContent = name;
    b.onclick = click;
    parent.append(b);
    return b;
  }
  let generation = 0;
  let caps = false,
    mask = 0,
    repeat,
    delay;
  function stopRepeat() {
    clearInterval(repeat);
    clearTimeout(delay);
  }
  function repeatable(b, action) {
    b.oncontextmenu = (e) => e.preventDefault();
    b.onpointerdown = (e) => {
      if (!e.isPrimary || e.button !== 0) return;
      stopRepeat();
      b.setPointerCapture(e.pointerId);
      action();
      delay = setTimeout(() => {
        repeat = setInterval(action, 75);
      }, 400);
    };
    b.onpointerup = b.onpointercancel = b.onlostpointercapture = stopRepeat;
    b.onclick = (e) => {
      if (!e.detail) action();
    };
  }
  function modifiers(parent, read, write) {
    mods.forEach((name, i) =>
      button(parent, name, () => write(read() ^ (1 << i))),
    );
    return (value) =>
      [...parent.children].forEach((b, i) =>
        b.setAttribute("aria-pressed", String(!!(value & (1 << i)))),
      );
  }
  const paint = modifiers(q("#mods"), () => mask, setMask);
  function setMask(value) {
    mask = value;
    paint(mask);
    for (const b of q("#physical").querySelectorAll("button"))
      b.textContent = label(b.dataset.code, mask);
  }
  function press(key) {
    const value = caps && /^[A-Z]$/.test(key) && !(mask & 11) ? mask ^ 4 : mask;
    setMask(0);
    send("chord", value, 0, key);
  }
  function choose(next) {
    stopRepeat();
    if (next !== "clip") {
      generation++;
      q("#clipText").value = "";
      q("#clipStatus").textContent = "";
    }
    const rows = layouts[next];
    q("#textKeys").hidden = next !== "text";
    q("#clip").hidden = next !== "clip";
    q("#mods").hidden = !rows;
    q("#physical").hidden = !rows;
    q("#physical").replaceChildren();
    q("#keyModes")
      .querySelectorAll("button")
      .forEach((b) =>
        b.setAttribute("aria-pressed", String(b.dataset.layout === next)),
      );
    for (const row of rows || []) {
      const div = document.createElement("div");
      q("#physical").append(div);
      for (const key of row) {
        const b = button(div, label(key), () => press(key));
        b.dataset.code = key;
        if (key === "Caps") {
          b.setAttribute("aria-pressed", String(caps));
          b.onclick = () => {
            caps = !caps;
            b.setAttribute("aria-pressed", String(caps));
          };
        }
        if (key === "Space") b.style.flex = 2.5;
        if (key === "Backspace") {
          b.setAttribute("aria-label", "退格");
          repeatable(b, () => press(key));
        }
      }
    }
    setMask(0);
    q("#tools").scrollTop = 0;
  }
  for (const [id, title] of [
    ["text", "文字"],
    ["abc", "ABC"],
    ["symbols", "符号"],
    ["fn", "F1–12"],
    ["num", "数字"],
    ["clip", "剪贴板"],
  ]) {
    button(q("#keyModes"), title, () => choose(id)).dataset.layout = id;
  }
  repeatable(q('[data-key="back"]'), () => send("back"));
  choose("text");
  // Custom shortcuts are one validated chord each, never script strings.
  const store = "pocketPad.shortcuts." + os;
  let custom = [],
    editing = -1,
    editMask = 0;
  try {
    const parsed = JSON.parse(localStorage.getItem(store) || "[]");
    if (Array.isArray(parsed))
      custom = parsed
        .filter(
          (c) =>
            c &&
            typeof c.title === "string" &&
            keys.includes(c.key) &&
            Number.isInteger(c.mask) &&
            c.mask >= 0 &&
            c.mask <= 15,
        )
        .slice(0, 24);
  } catch {}
  const dialog = q("#editor"),
    keySelect = q("#keySelect"),
    title = q("#shortcutName");
  for (const k of keys)
    keySelect.add(
      new Option(k.startsWith("Num") ? "数字区 " + label(k) : label(k), k),
    );
  function describe(c) {
    return [...mods.filter((_, i) => c.mask & (1 << i)), label(c.key)].join(
      " + ",
    );
  }
  const editPaint = modifiers(
    q("#editMods"),
    () => editMask,
    (v) => {
      editMask = v;
      editPaint(v);
      preview();
    },
  );
  function preview() {
    q("#preview").textContent = describe({
      key: keySelect.value,
      mask: editMask,
    });
  }
  keySelect.onchange = preview;
  function edit(index) {
    const item = custom[index] || { title: "", key: "T", mask: mac ? 8 : 1 };
    editing = index;
    editMask = item.mask;
    editPaint(editMask);
    title.value = item.title;
    keySelect.value = item.key;
    q("#removeShortcut").hidden = index < 0;
    q("#editTitle").textContent = index < 0 ? "添加快捷键" : "编辑快捷键";
    q("#saveProblem").textContent = "";
    preview();
    dialog.showModal();
  }
  function render() {
    const area = q("#custom");
    area.replaceChildren();
    custom.forEach((item, i) => {
      const div = document.createElement("div");
      const run = button(div, item.title, () =>
        send("chord", item.mask, 0, item.key),
      );
      const small = document.createElement("small");
      small.textContent = describe(item);
      run.append(small);
      button(div, "编辑", () => edit(i)).setAttribute(
        "aria-label",
        "编辑 " + item.title,
      );
      area.append(div);
    });
    area.hidden = !custom.length;
    q("#addShortcut").disabled = custom.length >= 24;
  }
  function persist(list) {
    try {
      localStorage.setItem(store, JSON.stringify(list));
    } catch {
      q("#saveProblem").textContent = "浏览器无法保存，请检查网站存储权限";
      return;
    }
    custom = list;
    render();
    dialog.close();
  }
  q("#addShortcut").onclick = () => edit(-1);
  q("#saveShortcut").onclick = () => {
    const item = {
      key: keySelect.value,
      mask: editMask,
      title: title.value.trim() || q("#preview").textContent,
    };
    const list = [...custom];
    list[editing < 0 ? list.length : editing] = item;
    persist(list);
  };
  q("#removeShortcut").onclick = () => {
    if (editing >= 0) persist(custom.filter((_, i) => i !== editing));
  };
  q("#dismiss").onclick = () => dialog.close();
  render();
  const clip = q("#clipText"),
    msg = q("#clipStatus");

  function selectClip() {
    clip.focus();
    clip.select();
    clip.setSelectionRange(0, clip.value.length);
  }
  q("#pastePhone").onclick = async () => {
    const id = generation;
    try {
      const text = await navigator.clipboard.readText();
      if (id !== generation) return;
      clip.value = text;
      msg.textContent = text ? "已读取手机文字" : "手机剪贴板没有文字";
    } catch {
      if (id === generation) {
        clip.focus();
        msg.textContent = "请长按输入框，选择粘贴";
      }
    }
  };
  q("#copyPhone").onclick = async () => {
    const id = generation;
    if (!clip.value) {
      msg.textContent = "请先读取或输入文字";
      return;
    }
    try {
      await navigator.clipboard.writeText(clip.value);
      if (id === generation) msg.textContent = "已复制到手机";
    } catch {
      if (id === generation) {
        selectClip();
        msg.textContent = "已选中文字，请手动复制";
      }
    }
  };
  async function transfer(read) {
    const token = session(),
      id = generation;
    if (!token) return;
    const body = read ? "" : clip.value;
    if (!read && !body) {
      msg.textContent = "请先输入或粘贴文字";
      return;
    }
    if (new TextEncoder().encode(body).length > 32768) {
      msg.textContent = "文字超过 32 KiB";
      return;
    }
    q("#pull").disabled = q("#push").disabled = true;
    msg.textContent = "传输中…";
    try {
      const r = await fetch(read ? "/clipboard/read" : "/clipboard/write", {
        method: "POST",
        body,
        headers: { Authorization: "Bearer " + token },
        signal: AbortSignal.timeout(4000),
      });
      if (!r.ok)
        throw Error(
          {
            403: "请在电脑托盘勾选「本次允许手机读取剪贴板」",
            401: "请重新连接",
            413: "文字超过 32 KiB",
            422: "电脑剪贴板没有文字",
          }[r.status] || "剪贴板不可用，请重试",
        );
      const text = read ? await r.text() : "";
      if (id !== generation || token !== session()) return;
      if (read) clip.value = text;
      msg.textContent = read
        ? "已读取，点「复制到手机」完成同步"
        : "已写入电脑剪贴板";
    } catch (err) {
      if (id === generation) msg.textContent = err.message;
    } finally {
      q("#pull").disabled = q("#push").disabled = false;
    }
  }
  q("#pull").onclick = () => transfer(true);
  q("#push").onclick = () => transfer(false);
  function hide() {
    stopRepeat();
    setMask(0);
    generation++;
    clip.value = "";
    msg.textContent = "";
    if (dialog.open) dialog.close();
  }
  window.addEventListener("blur", stopRepeat);
  document.addEventListener("visibilitychange", () => {
    if (document.hidden) hide();
  });
  return { hide, stopRepeat };
}
