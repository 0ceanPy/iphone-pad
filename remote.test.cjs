const test = require("node:test");
const assert = require("node:assert/strict");
const vm = require("node:vm");
const source = require("node:fs").readFileSync(
  __dirname + "/remote.js",
  "utf8",
);
function makeContext() {
  const buttons = new Map(),
    sent = [];
  function $(id) {
    if (!buttons.has(id)) {
      const attrs = {};
      buttons.set(id, {
        setAttribute: (key, value) => (attrs[key] = value),
        removeAttribute: (key) => delete attrs[key],
        getAttribute: (key) => attrs[key],
        addEventListener() {},
      });
    }
    return buttons.get(id);
  }
  const ctx = {
    clearInterval,
    performance,
    URL,
    location: new URL("https://10.0.1.1:8443"),
    $,
    document: { addEventListener() {} },
    emit: (...args) => sent.push(args),
  };
  vm.runInNewContext(source, ctx);
  return { ctx, $, sent };
}
test("only explicit private IPv4 origins, no QR credentials", () => {
  const {
    ctx: { lanOrigin },
  } = makeContext();
  for (const bad of [
    "javascript:alert(1)",
    "https://example.org",
    "http://10.0.0.2/#pair=secret",
    "127.0.0.1",
    "10.0.0.2:65536",
    "10.0.0.2:0",
    "010.0.0.1",
    "10.1.1.1@192.168.0.1",
    "172.32.0.1",
    "10.2.3.256",
    "192.168.0.1?token=1",
  ])
    assert.equal(lanOrigin(bad), "");
  assert.equal(lanOrigin("172.16.0.1:8080"), "http://172.16.0.1:8080");
  assert.equal(
    lanOrigin("https://192.168.2.3:38172/"),
    "https://192.168.2.3:38172",
  );
  assert.equal(lanOrigin("10.0.0.2"), "https://10.0.0.2:8443");
});
for (const mac of [true, false])
  test((mac ? "Mac" : "Windows") + " PowerPoint + video keys", () => {
    const { ctx, $, sent } = makeContext();
    ctx.setupHosts = () => {};
    ctx.createRemote(mac ? "darwin" : "windows");
    for (const id of [
      "firstSlide",
      "currentSlide",
      "laser",
      "laser",
      "black",
      "white",
      "fullscreen",
      "videoMode",
      "rewind",
      "forward",
      "fullscreen",
    ])
      $("#" + id).onclick();
    assert.deepEqual(
      sent.map(([kind, mask, y, key]) => [kind, mask, y, key]),
      [
        ...(mac
          ? [
              [12, "Enter"],
              [8, "Enter"],
              [8, "L"],
              [8, "A"],
            ]
          : [
              [0, "F5"],
              [4, "F5"],
              [1, "L"],
              [1, "A"],
            ]),
        [0, "B"],
        [0, "W"],
        mac ? [9, "F"] : [0, "F11"],
        [0, "J"],
        [0, "L"],
        [0, "F"],
      ].map(([mask, key]) => ["chord", mask, 0, key]),
    );
  });
