// Gesture recognition stays independent of network and DOM event delivery.
function createTrackpad({
  send,
  active,
  settings,
  now = () => performance.now(),
  frame = requestAnimationFrame,
  cancel = cancelAnimationFrame,
}) {
  let gesture = null,
    coast = 0,
    lastTap = null;
  function stopMotion() {
    if (coast) cancel(coast);
    coast = 0;
  }
  function reset() {
    stopMotion();
    if (gesture) {
      clearTimeout(gesture.hold);
      clearInterval(gesture.pulse);
    }
    gesture = null;
    active("");
  }
  function abort() {
    const release = gesture?.drag;
    reset();
    lastTap = null;
    if (release) send("release");
  }
  function center(points) {
    let x = 0,
      y = 0;
    for (const point of points) {
      x += point.clientX;
      y += point.clientY;
    }
    return { x: x / points.length, y: y / points.length };
  }
  function span(points) {
    return Math.hypot(
      points[1].clientX - points[0].clientX,
      points[1].clientY - points[0].clientY,
    );
  }
  function hold(g) {
    if (gesture !== g || g.drag) return;
    g.drag = true;
    active("拖动");
    g.pulse = setInterval(() => send("move", 0, 0), 650);
    send("hold");
  }
  function start(points) {
    const braking = !!coast;
    stopMotion();
    if (points.length > 3 || gesture?.drag) {
      abort();
      return;
    }
    const { x, y } = center(points),
      t = now();
    const second =
      points.length === 1 &&
      lastTap &&
      t - lastTap.t < 280 &&
      Math.hypot(x - lastTap.x, y - lastTap.y) < 28;
    lastTap = null;
    reset();
    const g = (gesture = {
      n: points.length,
      braking,
      x,
      y,
      originX: x,
      originY: y,
      start: t,
      time: t,
      second,
      mode: "",
      drag: false,
      rx: 0,
      ry: 0,
      velocity: 0,
      scroll: 0,
      distance: points.length === 2 ? span(points) : 0,
      config: settings(),
    });
    active("触控");
    if (g.n === 1) g.hold = setTimeout(() => hold(g), 420);
  }
  function wheel(g, delta) {
    g.scroll += (delta * g.config.scroll) / 26;
    const ticks = Math.trunc(g.scroll);
    if (ticks) {
      g.scroll -= ticks;
      send("scroll", 0, Math.max(-10, Math.min(10, ticks)));
    }
  }
  function inertia(g) {
    let t = now(),
      v = Math.max(-1.6, Math.min(1.6, g.velocity));
    if (!g.config.inertia || Math.abs(v) < 0.22 || t - g.time > 85) return;
    const tick = () => {
      const current = now(),
        dt = current - t;
      coast = 0;
      if (dt > 90) return;
      t = current;
      v *= Math.exp(-dt / 165);
      wheel(g, v * dt);
      if (Math.abs(v) > 0.045) coast = frame(tick);
    };
    coast = frame(tick);
  }
  function move(points) {
    const g = gesture;
    if (!g || points.length !== g.n || g.mode === "done") return;
    const { x, y } = center(points),
      dx = x - g.x,
      dy = y - g.y,
      t = now(),
      dt = Math.max(4, t - g.time);
    const distance = Math.hypot(dx, dy);
    if (g.n === 3) {
      if (distance < 46) return;
      const horizontal = Math.abs(dx) > Math.abs(dy);
      g.mode = "done";
      send(
        horizontal
          ? dx < 0
            ? "spaceNext"
            : "spacePrev"
          : dy < 0
            ? "overview"
            : "desktop",
      );
      active(horizontal ? "切换桌面" : dy < 0 ? "窗口总览" : "显示桌面");
      return;
    }
    if (g.n === 2) {
      const separation = span(points),
        change = separation - g.distance;
      if (!g.mode) {
        if (Math.abs(change) >= 12 && Math.abs(change) > distance * 1.3) {
          g.mode = "zoom";
          active("缩放");
        } else if (distance >= 5) {
          g.mode = "scroll";
          active("滚动");
        } else return;
      }
      if (g.mode === "zoom") {
        const steps = Math.trunc(change / 24);
        for (let i = 0; i < Math.min(4, Math.abs(steps)); i++)
          send(steps > 0 ? "zoomIn" : "zoomOut");
        g.distance += steps * 24;
      } else {
        g.velocity = dt > 75 ? 0 : g.velocity * 0.4 + (dy / dt) * 0.6;
        wheel(g, dy);
      }
    } else {
      // Accumulate sub-threshold motion by retaining the previous accepted point.
      if (distance < (g.mode || g.drag ? 0.55 : 2.5)) return;
      clearTimeout(g.hold);
      g.mode = "move";
      if (g.second) hold(g);
      const velocity = distance / dt;
      const gain =
        g.config.speed *
        (1 +
          g.config.accel * Math.min(1, Math.max(0, (velocity - 0.22) / 1.25)));
      g.rx += dx * gain;
      g.ry += dy * gain;
      let mx = Math.round(g.rx),
        my = Math.round(g.ry);
      g.rx -= mx;
      g.ry -= my;
      while (mx || my) {
        const sx = Math.max(-500, Math.min(500, mx)),
          sy = Math.max(-500, Math.min(500, my));
        send("move", sx, sy);
        mx -= sx;
        my -= sy;
      }
    }
    g.time = t;
    g.x = x;
    g.y = y;
  }
  function finish() {
    const g = gesture;
    if (!g) return;
    reset();
    if (g.drag) send("release");
    else if (g.mode === "scroll") inertia(g);
    else if (!g.braking && !g.mode && g.n < 3 && now() - g.start < 420) {
      send(g.n === 1 ? "click" : "secondary");
      if (g.n === 1 && !g.second)
        lastTap = { t: now(), x: g.originX, y: g.originY };
    }
  }
  return {
    start,
    move,
    finish,
    abort,
    reset,
    stopMotion,
    get count() {
      return gesture?.n || 0;
    },
    get dragging() {
      return !!gesture?.drag;
    },
  };
}
