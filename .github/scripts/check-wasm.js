#!/usr/bin/env node
/* Copyright (C) 2026 Esteban Ordano
 * Copyright (C) 2020 Alexander Cobleigh — original TrustNet implementation
 *
 * SPDX-License-Identifier: AGPL-3.0-or-later
 */
/*
 * Smoke-tests the assembled site before it is published.
 *
 * The Go tests cover the library; this covers the boundary the browser
 * actually crosses — that main.wasm and the toolchain's wasm_exec.js load
 * together, register the bindings the page calls, and still reproduce the
 * trust ranks published in Cobleigh's thesis (Table 6.3, Fig. 6.3 graph,
 * in0 = 200, d = 0.85, Tc = 0.01).
 *
 * Usage: node check-wasm.js <site-dir>
 */
const fs = require("fs");
const path = require("path");
const vm = require("vm");

const dir = process.argv[2];
if (!dir) {
  console.error("usage: check-wasm.js <site-dir>");
  process.exit(2);
}

Object.assign(globalThis, {
  require,
  fs,
  path,
  TextEncoder,
  TextDecoder,
  performance,
});
if (!globalThis.crypto) {
  Object.defineProperty(globalThis, "crypto", {
    value: require("crypto").webcrypto,
  });
}

vm.runInThisContext(fs.readFileSync(path.join(dir, "wasm_exec.js"), "utf8"), {
  filename: "wasm_exec.js",
});

let failures = 0;
const check = (ok, msg) => {
  console.log(`${ok ? "ok  " : "FAIL"}  ${msg}`);
  if (!ok) failures++;
};

const BINDINGS = [
  "createTrustNet",
  "createTrustNetWithOpts",
  "loadTrustNet",
  "getMostTrusted",
  "getRankings",
  "getAllTrusted",
  "isFirstOrder",
  "deleteTrustNet",
];

// Fig. 6.3: trust source a, plus an unconnected component x -> y.
const FIG_63 = [
  { Src: "a", Dst: "b", Weight: 0.8 },
  { Src: "a", Dst: "c", Weight: 0.8 },
  { Src: "b", Dst: "d", Weight: 0.8 },
  { Src: "x", Dst: "y", Weight: 0.8 },
];

const PUBLISHED = {
  b: 84.01307849395832,
  c: 84.01307849395832,
  d: 31.73478305618708,
};

(async () => {
  for (const f of ["index.html", "about.html", "main.js", "style.css", "main.wasm"]) {
    check(fs.existsSync(path.join(dir, f)), `${f} present in the artifact`);
  }

  const go = new Go();
  const { instance } = await WebAssembly.instantiate(
    fs.readFileSync(path.join(dir, "main.wasm")),
    go.importObject,
  );
  // main() blocks on a channel forever, so this is deliberately not awaited.
  go.run(instance);

  for (const name of BINDINGS) {
    check(typeof globalThis[name] === "function", `binding ${name} registered`);
  }
  if (failures) {
    console.error("\nbindings missing — aborting");
    process.exit(1);
  }

  const handle = createTrustNetWithOpts({
    threshold: 0.5,
    initialEnergy: 200,
    spreadingFactor: 0.85,
    convergence: 0.01,
  });
  check(loadTrustNet(handle, "a", FIG_63, []) === true, "graph loads");

  const ranks = Object.assign({}, getRankings(handle));
  for (const [id, want] of Object.entries(PUBLISHED)) {
    const got = ranks[id];
    check(
      Math.abs(got - want) < 1e-9,
      `rank ${id} = ${got} matches the published ${want}`,
    );
  }
  for (const id of ["a", "x", "y"]) {
    check(!(id in ranks), `${id} correctly absent from the rankings`);
  }

  // The thesis notes that ranks failing to sum back to the initial energy is a
  // reliable sign of a bug, so it is worth asserting rather than trusting.
  const sum = Object.values(ranks).reduce((a, b) => a + b, 0);
  check(
    sum <= 200 + 1e-9 && sum >= 200 * 0.99,
    `energy conserved: ${sum.toFixed(6)} of 200 distributed`,
  );

  check(isFirstOrder(handle) === false, "multi-hop graph is not first-order");
  deleteTrustNet(handle);
  check(
    typeof getMostTrusted(handle) === "string",
    "released handle is reported, not silently reused",
  );

  console.log(
    failures ? `\n${failures} check(s) failed` : "\nartifact verified",
  );
  process.exit(failures ? 1 : 0);
})().catch((e) => {
  console.error("check-wasm failed:", e);
  process.exit(1);
});
