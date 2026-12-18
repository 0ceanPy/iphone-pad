const test = require("node:test");
const assert = require("node:assert/strict");
const source = require("node:fs").readFileSync(
  __dirname + "/gestures.js",
  "utf8",
);
const create = require("node:vm").runInNewContext(source + "\ncreateTrackpad", {
  setTimeout,
  clearTimeout,
  setInterval,
  clearInterval,
});

function rig(options = {}) {
  let time = 0,
    next = null;
  const log = [];
  const pad = create({
    send: (...event) => log.push(event),
    active: () => {},
    settings: () => ({
      speed: 1,
      accel: 1,
      scroll: 1,
      inertia: true,
      ...options,
    }),
    now: () => time,
    frame: (callback) => {
      next = callback;
      return 1;
    },
    cancel: () => {
      next = null;
    },
  });
  const points = (values) =>
    values.map(([clientX, clientY]) => ({ clientX, clientY }));
  return {
    log,
    pad,
    keys: () => log.map((e) => e[0]),
    start: (...values) => pad.start(points(values)),
    move: (ms, ...values) => {
      time += ms;
      pad.move(points(values));
    },
    tick: () => {
      time += 16;
      const f = next;
      next = null;
      f?.();
    },
  };
}
test("slow movement filters jitter, fast movement accelerates, gain can be disabled", () => {
  function run(ms, accel) {
    const r = rig({ accel });
    r.start([0, 0]);
    r.move(5, [1, 1]);
    assert.equal(r.log.length, 0);
    r.move(ms, [20, 0]);
    r.pad.finish();
    return r.log[0][1];
  }
  assert.equal(run(150, 1), 20);
  assert.equal(run(5, 1), 40);
  assert.equal(run(5, 0), 20);
});
test("double tap drag releases once on interruption", () => {
  const r = rig();
  r.start([30, 20]);
  r.pad.finish();
  r.start([33, 20]);
  r.move(30, [50, 20]);
  r.pad.abort();
  r.pad.finish();
  assert.deepEqual(r.keys(), ["click", "hold", "move", "release"]);
});
test("pinch and scroll stay separate", () => {
  const r = rig();
  r.start([0, 0], [80, 0]);
  r.move(16, [-15, 0], [95, 0]);
  r.move(16, [0, 45], [80, 45]);
  r.pad.finish();
  assert.deepEqual(r.keys(), ["zoomIn", "zoomOut"]);
});
test("inertia slows to a stop, can be interrupted or disabled", () => {
  for (const mode of ["on", "stop", "off"]) {
    const r = rig({ inertia: mode !== "off" });
    r.start([0, 0], [80, 0]);
    r.move(18, [0, 30], [80, 30]);
    r.pad.finish();
    if (mode === "stop") r.pad.stopMotion();
    for (let i = 0; i < 60; i++) r.tick();
    const n = r.log.length;
    assert.equal(n > 1, mode === "on");
    for (let i = 0; i < 30; i++) r.tick();
    assert.equal(r.log.length, n);
  }
});
test("three fingers send one action per swipe", () => {
  for (const [x, y, key] of [
    [60, 0, "spacePrev"],
    [-60, 0, "spaceNext"],
    [0, -60, "overview"],
    [0, 60, "desktop"],
  ]) {
    const r = rig();
    r.start([0, 0], [30, 0], [60, 0]);
    r.move(16, [x, y], [30 + x, y], [60 + x, y]);
    r.move(16, [0, 0], [30, 0], [60, 0]);
    r.pad.finish();
    assert.deepEqual(r.keys(), [key]);
  }
});
test("two-finger tap, cancellation and three-finger tap", () => {
  const r = rig();
  r.start([0, 0], [30, 0]);
  r.pad.finish();
  r.start([0, 0]);
  r.pad.abort();
  r.start([0, 0], [30, 0], [60, 0]);
  r.pad.finish();
  assert.deepEqual(r.keys(), ["secondary"]);
});

test("a tap that stops inertia never clicks the desktop", () => {
  const r = rig();
  r.start([0, 0], [80, 0]);
  r.move(18, [0, 30], [80, 30]);
  r.pad.finish();
  r.start([12, 45]);
  r.pad.finish();
  r.tick();
  assert.deepEqual(r.keys(), ["scroll"]);
});
