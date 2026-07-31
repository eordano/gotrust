/* Copyright (C) 2026 Esteban Ordano
 * Copyright (C) 2020 Alexander Cobleigh — original TrustNet implementation
 *
 * SPDX-License-Identifier: AGPL-3.0-or-later
 */
/* Appleseed trust propagation — tutorial and visualisation.
 *
 * All ranking is done by the Go library compiled to WebAssembly; nothing here
 * reimplements the metric. This file owns the wizard, layout, rendering and
 * interaction.
 */

// Alphabetical, one per letter. Erin rather than Eve, and Mallory kept back
// past the usual group size, so nobody is cast as an adversary by default.
const NAMES = [
  "Alice", "Bob", "Carol", "Dave", "Erin", "Frank",
  "Grace", "Heidi", "Ivan", "Judy", "Ken", "Lena",
  "Mallory", "Niaj", "Olivia", "Peggy",
];

const PARAMS = [
  {
    id: "energy",
    label: "Initial energy",
    min: 1, max: 500, step: 1, value: 200, digits: 0,
    note: "The pool injected at the trust source. Ziegler &amp; Lausen suggest 200.",
  },
  {
    // Capped below 1: at exactly 1 no participant retains any trust and every
    // rank collapses to zero, so the library rejects it.
    id: "spread",
    label: "Spreading factor",
    min: 0.05, max: 0.95, step: 0.05, value: 0.85, digits: 2,
    note: "The share each participant passes on; they keep the rest. Lower values keep trust close to the source.",
  },
  {
    id: "conv",
    label: "Convergence threshold",
    min: 0.0001, max: 1, step: 0.0001, value: 0.01, digits: 4,
    note: "Iteration stops once no rank moves by more than this. It is an absolute amount, so what matters is its size relative to the energy pool.",
  },
  {
    id: "thresh",
    label: "High-trust threshold",
    min: 0, max: 1, step: 0.05, value: 0.5, digits: 2,
    note: "The direct weight at which the source counts an assignment as high trust.",
  },
];

const SEQ = ["#cde2fb", "#9ec5f4", "#6da7ec", "#3987e5", "#256abf", "#184f95", "#0d366b"];

const state = {
  step: 1,
  started: false,
  edges: [],
  nodeIds: [],
  root: null,
  distrusted: new Set(),
  rankings: {},
  mostTrusted: new Set(),
  firstOrder: false,
  derived: new Map(),
  derivedFirstOrder: new Set(),
  derivedMax: 1,
  firstOrderRows: 0,
  nodes: new Map(),
  ready: false,
};

const el = (id) => document.getElementById(id);

/* ------------------------------------------------------------ graph data -- */

function weightOf(src, dst) {
  const e = state.edges.find(([s, d]) => s === src && d === dst);
  return e ? e[2] : 0;
}

// A weight of 0 means "no assignment", so the edge is removed rather than kept
// at zero — Appleseed divides by total outgoing weight, and a zero-weight edge
// is not the same thing as an absent one.
function setWeight(src, dst, w) {
  const i = state.edges.findIndex(([s, d]) => s === src && d === dst);
  if (!(w > 0)) {
    if (i >= 0) state.edges.splice(i, 1);
    return;
  }
  const clamped = Math.min(1, w);
  if (i >= 0) state.edges[i][2] = clamped;
  else state.edges.push([src, dst, clamped]);
}

// A starter web: a shallow tree so trust has to travel more than one hop, plus
// a few cross-links so some people are vouched for by more than one peer.
function seedEdges(ids) {
  const weights = [0.75, 0.5, 0.9, 0.6, 0.4, 0.8];
  const edges = [];
  for (let i = 1; i < ids.length; i++) {
    const parent = ids[Math.floor((i - 1) / 2)];
    edges.push([parent, ids[i], weights[i % weights.length]]);
  }
  for (let i = 3; i < ids.length; i += 3) {
    const from = ids[i - 2];
    const to = ids[i];
    if (from !== to && !edges.some(([s, d]) => s === from && d === to)) {
      edges.push([from, to, 0.5]);
    }
  }
  return edges;
}

function nextName() {
  for (const n of NAMES) if (!state.nodeIds.includes(n)) return n;
  return `Participant ${state.nodeIds.length + 1}`;
}

function rebuildNodes() {
  // nodeIds is authoritative, so a participant whose every assignment is
  // cleared still keeps their row and column in the matrix.
  const ids = new Set(state.nodeIds);
  for (const [src, dst] of state.edges) {
    ids.add(src);
    ids.add(dst);
  }
  state.nodeIds = [...ids];

  const svg = el("graph");
  const w = svg.clientWidth || 800;
  const h = svg.clientHeight || 520;

  const next = new Map();
  state.nodeIds.forEach((id, i) => {
    const prev = state.nodes.get(id);
    if (prev) {
      next.set(id, prev);
      return;
    }
    const angle = (i / Math.max(state.nodeIds.length, 1)) * Math.PI * 2;
    next.set(id, {
      id,
      x: w / 2 + Math.cos(angle) * Math.min(w, h) * 0.3,
      y: h / 2 + Math.sin(angle) * Math.min(w, h) * 0.3,
    });
  });
  state.nodes = next;
}

/* ---------------------------------------------------------------- wasm ---- */

async function loadWasm() {
  const go = new Go();
  const result = await WebAssembly.instantiateStreaming(
    fetch("main.wasm"),
    go.importObject,
  );
  go.run(result.instance);
}

function currentOpts() {
  return {
    threshold: +el("thresh").value,
    initialEnergy: +el("energy").value,
    spreadingFactor: +el("spread").value,
    convergence: +el("conv").value,
  };
}

function assignments() {
  return state.edges.map(([Src, Dst, Weight]) => ({ Src, Dst, Weight }));
}

// Runs one Appleseed pass. The handle is always released, so a thrown error
// cannot leak an instance on the Go side.
function runFrom(root, opts, distrusted) {
  const handle = createTrustNetWithOpts(opts);
  try {
    const loaded = loadTrustNet(handle, root, assignments(), distrusted);
    if (loaded !== true) throw new Error(String(loaded));
    return {
      rankings: Object.assign({}, getRankings(handle)),
      mostTrusted: new Set(getMostTrusted(handle) || []),
      firstOrder: isFirstOrder(handle) === true,
    };
  } finally {
    deleteTrustNet(handle);
  }
}

function compute() {
  const opts = currentOpts();
  const distrusted = [...state.distrusted];

  const primary = runFrom(state.root, opts, distrusted);
  state.rankings = primary.rankings;
  state.mostTrusted = primary.mostTrusted;
  state.firstOrder = primary.firstOrder;

  // Everyone is their own trust source; the derived matrix is one pass per
  // viewpoint over the same assignments.
  state.derived = new Map();
  state.derivedFirstOrder = new Set();
  let max = 0;
  for (const id of state.nodeIds) {
    let ranks = {};
    try {
      const r = runFrom(id, opts, distrusted);
      ranks = r.rankings;
      // A first-order viewpoint skips Appleseed and reports raw edge weights,
      // so its row is on a 0–1 scale rather than the energy scale. Those rows
      // stay out of the shared colour scale and are marked instead.
      if (r.firstOrder) state.derivedFirstOrder.add(id);
    } catch {
      ranks = {};
    }
    state.derived.set(id, ranks);
    if (!state.derivedFirstOrder.has(id)) {
      for (const v of Object.values(ranks)) if (v > max) max = v;
    }
  }
  state.derivedMax = max || 1;
}

/* -------------------------------------------------------------- layout ---- */

// Hop distance from the trust source, following outgoing edges. Appleseed's
// energy decays with each hop, so depth is the meaningful spatial axis here.
function computeDepths() {
  const adj = new Map();
  for (const [src, dst] of state.edges) {
    if (!adj.has(src)) adj.set(src, []);
    adj.get(src).push(dst);
  }
  const depth = new Map([[state.root, 0]]);
  let frontier = [state.root];
  while (frontier.length) {
    const next = [];
    for (const id of frontier) {
      for (const dst of adj.get(id) || []) {
        if (!depth.has(dst)) {
          depth.set(dst, depth.get(id) + 1);
          next.push(dst);
        }
      }
    }
    frontier = next;
  }
  return depth;
}

// Radial layered layout: concentric rings are hops from the trust source.
// Within a ring, participants are ordered by the mean angle of whoever vouched
// for them, which keeps edge crossings down without a physics simulation.
function layout() {
  const svg = el("graph");
  const w = svg.clientWidth || 800;
  const h = svg.clientHeight || 520;
  const cx = w / 2;
  const cy = h / 2;

  const depth = computeDepths();
  const reachable = state.nodeIds.filter((id) => depth.has(id));
  const orphans = state.nodeIds.filter((id) => !depth.has(id));

  const rings = new Map();
  for (const id of reachable) {
    const d = depth.get(id);
    if (!rings.has(d)) rings.set(d, []);
    rings.get(d).push(id);
  }

  const maxDepth = Math.max(0, ...rings.keys());
  // Elliptical rings fill a wide canvas; circular ones would waste the sides.
  const padX = orphans.length ? 110 : 66;
  const padY = orphans.length ? 74 : 46;
  const gapX = maxDepth > 0 ? (w / 2 - padX) / maxDepth : 0;
  const gapY = maxDepth > 0 ? (h / 2 - padY) / maxDepth : 0;
  state.rings = { cx, cy, gapX, gapY, maxDepth };

  const preds = new Map();
  for (const [src, dst] of state.edges) {
    if (!preds.has(dst)) preds.set(dst, []);
    preds.get(dst).push(src);
  }

  const angle = new Map([[state.root, 0]]);
  const place = (id, a, d) => {
    const n = state.nodes.get(id);
    if (!n || n.pinned) return;
    angle.set(id, a);
    n.x = cx + Math.cos(a) * gapX * d;
    n.y = cy + Math.sin(a) * gapY * d;
  };

  const root = state.nodes.get(state.root);
  if (root && !root.pinned) {
    root.x = cx;
    root.y = cy;
  }

  for (let d = 1; d <= maxDepth; d++) {
    const ids = rings.get(d) || [];
    const keyed = ids.map((id) => {
      const ps = (preds.get(id) || []).filter((p) => angle.has(p));
      if (!ps.length) return { id, key: 0 };
      let sx = 0;
      let sy = 0;
      for (const p of ps) {
        sx += Math.cos(angle.get(p));
        sy += Math.sin(angle.get(p));
      }
      return { id, key: Math.atan2(sy, sx) };
    });
    keyed.sort((a, b) => a.key - b.key || a.id.localeCompare(b.id));

    const step = (Math.PI * 2) / keyed.length;
    // A small per-ring twist stops successive rings landing perfectly radially,
    // which would overlap a node with its own parent's edge.
    const offset = (keyed.length ? keyed[0].key : 0) + d * 0.28;
    keyed.forEach((k, i) => place(k.id, offset + i * step, d));
  }

  if (orphans.length) {
    const rx = w / 2 - 40;
    const ry = h / 2 - 28;
    const step = (Math.PI * 2) / orphans.length;
    orphans.forEach((id, i) => {
      const n = state.nodes.get(id);
      if (!n || n.pinned) return;
      const a = -Math.PI / 2 + i * step;
      n.x = cx + Math.cos(a) * rx;
      n.y = cy + Math.sin(a) * ry;
    });
  }
}

/* --------------------------------------------------------------- scales --- */

function maxRank() {
  let m = 0;
  for (const v of Object.values(state.rankings)) m = Math.max(m, v);
  return m || 1;
}

function rankColor(t) {
  const clamped = Math.max(0, Math.min(1, t));
  const pos = clamped * (SEQ.length - 1);
  const i = Math.min(SEQ.length - 2, Math.floor(pos));
  return mix(SEQ[i], SEQ[i + 1], pos - i);
}

function mix(a, b, t) {
  const pa = [1, 3, 5].map((i) => parseInt(a.slice(i, i + 2), 16));
  const pb = [1, 3, 5].map((i) => parseInt(b.slice(i, i + 2), 16));
  const out = pa.map((v, i) => Math.round(v + (pb[i] - v) * t));
  return `rgb(${out[0]},${out[1]},${out[2]})`;
}

function radiusFor(id) {
  if (id === state.root) return 13;
  const r = state.rankings[id] || 0;
  // Area proportional to rank keeps the visual weight honest.
  return 5 + Math.sqrt(r / maxRank()) * 13;
}

/* --------------------------------------------------------------- render --- */

const SVGNS = "http://www.w3.org/2000/svg";
const make = (tag, attrs = {}) => {
  const n = document.createElementNS(SVGNS, tag);
  for (const [k, v] of Object.entries(attrs)) n.setAttribute(k, v);
  return n;
};

function render() {
  const svg = el("graph");
  svg.textContent = "";

  const defs = make("defs");
  const marker = make("marker", {
    id: "arrow", viewBox: "0 0 8 8", refX: 7, refY: 4,
    markerWidth: 5, markerHeight: 5, orient: "auto-start-reverse",
  });
  marker.appendChild(make("path", { d: "M0,0 L8,4 L0,8 z", fill: "var(--axis)" }));
  defs.appendChild(marker);
  svg.appendChild(defs);

  const gRings = make("g");
  const r = state.rings;
  if (r && r.gapX > 0) {
    for (let d = 1; d <= r.maxDepth; d++) {
      gRings.appendChild(
        make("ellipse", {
          cx: r.cx, cy: r.cy, rx: r.gapX * d, ry: r.gapY * d, class: "hop-ring",
        }),
      );
      const label = make("text", {
        x: r.cx, y: r.cy - r.gapY * d - 5, class: "hop-label",
      });
      label.textContent = d === 1 ? "1 hop" : `${d} hops`;
      gRings.appendChild(label);
    }
  }
  svg.appendChild(gRings);

  const gEdges = make("g");
  const gNodes = make("g");
  svg.appendChild(gEdges);
  svg.appendChild(gNodes);

  for (const [src, dst, weight] of state.edges) {
    const a = state.nodes.get(src);
    const b = state.nodes.get(dst);
    if (!a || !b) continue;

    const muted = state.distrusted.has(src) || state.distrusted.has(dst);
    const rb = radiusFor(dst) + 6;
    const dx = b.x - a.x;
    const dy = b.y - a.y;
    const d = Math.hypot(dx, dy) || 1;

    gEdges.appendChild(
      make("line", {
        x1: a.x, y1: a.y,
        x2: b.x - (dx / d) * rb, y2: b.y - (dy / d) * rb,
        class: "edge",
        "stroke-width": (0.8 + weight * 2.4).toFixed(2),
        "marker-end": "url(#arrow)",
        opacity: muted ? 0.25 : 0.75,
      }),
    );
  }

  const max = maxRank();
  for (const n of state.nodes.values()) {
    const isRoot = n.id === state.root;
    const isDis = state.distrusted.has(n.id);
    const rank = state.rankings[n.id] || 0;
    const rr = radiusFor(n.id);

    const cls = ["node"];
    if (isRoot) cls.push("root");
    if (isDis) cls.push("distrusted");
    if (!isRoot && !isDis && state.mostTrusted.has(n.id)) cls.push("selected");

    const circle = make("circle", { cx: n.x, cy: n.y, r: rr, class: cls.join(" ") });
    if (!isRoot && !isDis) circle.setAttribute("fill", rankColor(rank / max));
    gNodes.appendChild(circle);

    // The paper draws the trust source as a double circle; keep the convention.
    if (isRoot) {
      gNodes.appendChild(
        make("circle", { cx: n.x, cy: n.y, r: rr - 3.5, class: "node root" }),
      );
    }

    const label = make("text", {
      x: n.x, y: n.y + rr + 13,
      class: "node-label" + (isDis ? " distrusted" : ""),
    });
    label.textContent = n.id;
    gNodes.appendChild(label);

    const hit = make("circle", {
      cx: n.x, cy: n.y, r: Math.max(rr + 8, 16), class: "node-hit",
    });
    hit.dataset.id = n.id;
    gNodes.appendChild(hit);
  }
}

function renderTable() {
  const tbody = document.querySelector("#ranks tbody");
  tbody.textContent = "";

  const rows = state.nodeIds
    .filter((id) => id !== state.root)
    .map((id) => ({ id, rank: state.rankings[id] || 0 }))
    .sort((a, b) => b.rank - a.rank || a.id.localeCompare(b.id));

  const max = maxRank();
  for (const row of rows) {
    const tr = document.createElement("tr");
    const dis = state.distrusted.has(row.id);
    if (dis) tr.className = "is-distrusted";

    const td1 = document.createElement("td");
    const sw = document.createElement("span");
    sw.className = "swatch";
    sw.style.background = dis ? "transparent" : rankColor(row.rank / max);
    if (dis) sw.style.boxShadow = "inset 0 0 0 1.5px var(--danger)";
    td1.appendChild(sw);
    td1.appendChild(document.createTextNode(row.id));

    const td2 = document.createElement("td");
    td2.className = "num";
    td2.textContent = row.rank ? row.rank.toFixed(4) : "—";

    const td3 = document.createElement("td");
    td3.className = "state";
    td3.textContent = dis
      ? "distrusted"
      : state.mostTrusted.has(row.id)
        ? "most trusted"
        : row.rank > 0
          ? "ranked"
          : "unreached";

    tr.append(td1, td2, td3);
    tbody.appendChild(tr);
  }

  el("table-note").textContent =
    `${rows.length} peers · ${state.mostTrusted.size} selected`;
}

function headerCell(id, scope) {
  const th = document.createElement("th");
  th.scope = scope;
  th.textContent = id;
  if (id === state.root) th.className = "is-root";
  return th;
}

// The assigned-trust matrix. Cells carrying an assignment are highlighted so
// the sparse set of deliberate choices stands out from the empty majority.
function buildMatrix(table, onChange) {
  table.textContent = "";
  const ids = state.nodeIds;

  const thead = document.createElement("thead");
  const hrow = document.createElement("tr");
  const corner = document.createElement("th");
  corner.textContent = "trusts →";
  corner.className = "corner";
  hrow.appendChild(corner);
  for (const id of ids) hrow.appendChild(headerCell(id, "col"));
  thead.appendChild(hrow);
  table.appendChild(thead);

  const tbody = document.createElement("tbody");
  for (const src of ids) {
    const tr = document.createElement("tr");
    tr.appendChild(headerCell(src, "row"));

    for (const dst of ids) {
      const td = document.createElement("td");
      if (src === dst) {
        const cell = document.createElement("div");
        cell.className = "cell-identity";
        cell.textContent = "1";
        cell.title = `${src} trusts themselves — identity, not passed to Appleseed`;
        td.appendChild(cell);
      } else {
        const w = weightOf(src, dst);
        const input = document.createElement("input");
        input.type = "number";
        input.min = "0";
        input.max = "1";
        input.step = "0.05";
        input.className = "cell-input" + (w > 0 ? " has-value" : "");
        input.value = w > 0 ? String(w) : "";
        input.title = `${src} trusts ${dst}`;
        input.setAttribute("aria-label", `${src} trusts ${dst}`);
        input.addEventListener("change", () => {
          const v = parseFloat(input.value);
          setWeight(src, dst, Number.isFinite(v) ? v : 0);
          input.classList.toggle("has-value", weightOf(src, dst) > 0);
          onChange();
        });
        td.appendChild(input);
      }
      tr.appendChild(td);
    }
    tbody.appendChild(tr);
  }
  table.appendChild(tbody);
}

// The derived matrix, as a sequential heatmap: one hue, light to dark, so
// magnitude reads without a legend of its own.
function renderDerived() {
  const table = el("derived");
  table.textContent = "";
  const ids = state.nodeIds;

  const thead = document.createElement("thead");
  const hrow = document.createElement("tr");
  const corner = document.createElement("th");
  corner.textContent = "sees ↓ →";
  corner.className = "corner";
  hrow.appendChild(corner);
  for (const id of ids) hrow.appendChild(headerCell(id, "col"));
  thead.appendChild(hrow);
  table.appendChild(thead);

  const tbody = document.createElement("tbody");
  let firstOrderRows = 0;

  for (const src of ids) {
    const tr = document.createElement("tr");
    const ranks = state.derived.get(src) || {};
    const marked =
      state.derivedFirstOrder.has(src) && Object.keys(ranks).length > 0;
    if (marked) firstOrderRows++;

    const th = headerCell(src, "row");
    if (marked) {
      th.textContent = `${src} †`;
      th.title = `${src}'s graph is first-order: values are edge weights (0–1), not energy ranks`;
      th.classList.add("is-firstorder");
    }
    tr.appendChild(th);

    for (const dst of ids) {
      const td = document.createElement("td");
      const cell = document.createElement("div");

      if (src === dst) {
        cell.className = "hcell identity";
        cell.textContent = "—";
        cell.title = `${src} is the trust source in this row and is never ranked`;
      } else {
        const v = ranks[dst] || 0;
        cell.className = "hcell" + (v > 0 ? "" : " zero");
        if (src === state.root) cell.classList.add("selected-row");

        if (v > 0 && marked) {
          // Off the shared scale — outlined, never filled, so it cannot be
          // compared by colour against the energy-scaled cells.
          cell.classList.add("offscale");
          cell.textContent = v.toFixed(2);
          cell.title = `${src} → ${dst}: ${v.toFixed(6)} (edge weight, first-order)`;
        } else if (v > 0) {
          const t = v / state.derivedMax;
          cell.style.background = rankColor(t);
          cell.style.color = t > 0.55 ? "#fcfcfb" : "#0b0b0b";
          cell.textContent = v >= 10 ? v.toFixed(1) : v.toFixed(2);
          cell.title = `${src} → ${dst}: ${v.toFixed(6)}`;
        } else {
          cell.textContent = "·";
          cell.title = `${src} → ${dst}: unreachable`;
        }
      }
      td.appendChild(cell);
      tr.appendChild(td);
    }
    tbody.appendChild(tr);
  }
  table.appendChild(tbody);
  state.firstOrderRows = firstOrderRows;

  el("derived-note").textContent =
    `${ids.length} viewpoints · heat scale 0 – ${state.derivedMax.toFixed(2)}`;

  const parts = [
    "A dash marks the row's own trust source; a dot means that peer is unreachable from that viewpoint and earns no energy at all.",
  ];
  if (firstOrderRows) {
    parts.push(
      "† marks first-order viewpoints, where nobody the source trusts extends trust onward. Appleseed is skipped for those, so the values are raw edge weights on a 0–1 scale — shown unshaded because they are not comparable with the energy-scaled cells.",
    );
  }
  if (state.distrusted.size) {
    parts.push(
      `The current distrust list (${[...state.distrusted].join(", ")}) is applied to every viewpoint here, not only the selected source.`,
    );
  }
  el("derived-foot").textContent = parts.join(" ");
}

function renderStats() {
  const energy = +el("energy").value;
  let sum = 0;
  for (const v of Object.values(state.rankings)) sum += v;

  const pct = Math.max(0, Math.min(100, (sum / energy) * 100));
  el("energy-bar").style.width = `${pct}%`;
  el("energy-frac").textContent = `${sum.toFixed(2)} / ${energy}`;

  el("energy-note").textContent = state.firstOrder
    ? "First-order graph: Appleseed is skipped, so ranks are edge weights and do not sum to the energy pool."
    : `${(100 - pct).toFixed(2)}% unaccounted — the residue left when iteration stopped.`;

  el("pill-order").textContent = state.firstOrder
    ? "first-order graph"
    : "Appleseed propagation";
  el("pill-nodes").textContent =
    `${state.nodeIds.length} participants · ${state.edges.length} assignments`;
}

function syncParamOutputs() {
  for (const p of PARAMS) {
    el(`${p.id}-out`).textContent = (+el(p.id).value).toFixed(p.digits);
  }

  // Propagation is exactly linear in the energy, so the pool is only a choice
  // of units. What actually decides how far the iteration runs — and therefore
  // how accurate the shares are — is energy divided by the threshold. Showing
  // the ratio keeps that coupling from being invisible.
  const ratio = +el("energy").value / +el("conv").value;
  const note = el("ratio-note");
  if (!note) return;

  let verdict;
  if (ratio >= 10000) verdict = "shares settle to within ~0.1%";
  else if (ratio >= 1000) verdict = "shares settle to within ~1%";
  else verdict = "stops early — shares can be several % off";

  note.textContent = `energy ÷ threshold = ${Math.round(ratio).toLocaleString()} · ${verdict}`;
  note.classList.toggle("warn", ratio < 1000);
}

/* ------------------------------------------------------------- pipeline --- */

function recompute({ relayout = false } = {}) {
  if (!state.ready || !state.started) return;
  syncParamOutputs();
  try {
    compute();
  } catch (e) {
    el("energy-note").textContent = `Error: ${e.message}`;
    return;
  }
  if (relayout) layout();
  render();
  renderTable();
  buildMatrix(el("matrix"), () => {
    rebuildNodes();
    recompute({ relayout: true });
  });
  renderDerived();
  renderStats();
}

function refreshRootOptions() {
  const sel = el("root");
  const keep = state.root;
  sel.textContent = "";
  for (const id of state.nodeIds) {
    const opt = document.createElement("option");
    opt.value = id;
    opt.textContent = id;
    sel.appendChild(opt);
  }
  sel.value = state.nodeIds.includes(keep) ? keep : state.nodeIds[0];
  state.root = sel.value;
}

/* --------------------------------------------------------------- wizard --- */

function buildParamBlock() {
  const host = el("param-block");
  host.textContent = "";
  for (const p of PARAMS) {
    const wrap = document.createElement("div");
    wrap.className = "slider";
    wrap.innerHTML =
      `<label for="${p.id}">${p.label} ` +
      `<span class="mono" id="${p.id}-out"></span></label>` +
      `<input type="range" id="${p.id}" min="${p.min}" max="${p.max}" ` +
      `step="${p.step}" value="${p.value}" />` +
      `<p class="note">${p.note}</p>`;
    host.appendChild(wrap);
  }
  for (const p of PARAMS) {
    el(p.id).addEventListener("input", () => {
      syncParamOutputs();
      recompute();
    });
  }
  syncParamOutputs();
}

function renderNameFields() {
  const host = el("names");
  host.textContent = "";
  state.nodeIds.forEach((name, i) => {
    const wrap = document.createElement("div");
    wrap.className = "name-field";

    const label = document.createElement("label");
    label.setAttribute("for", `name-${i}`);
    label.textContent = `Participant ${i + 1}`;

    const input = document.createElement("input");
    input.type = "text";
    input.id = `name-${i}`;
    input.value = name;
    input.autocomplete = "off";
    input.addEventListener("change", () => {
      const raw = input.value.trim();
      const old = state.nodeIds[i];
      if (!raw || raw === old) {
        input.value = old;
        return;
      }
      if (state.nodeIds.includes(raw)) {
        input.value = old;
        flash(el("wiz-hint"), "Names must be unique.");
        return;
      }
      // Renaming rewrites every assignment that mentions the old name, so the
      // trust the user has already entered survives the edit.
      state.nodeIds[i] = raw;
      for (const e of state.edges) {
        if (e[0] === old) e[0] = raw;
        if (e[1] === old) e[1] = raw;
      }
      if (state.root === old) state.root = raw;
      state.nodes.delete(old);
    });

    wrap.append(label, input);
    host.appendChild(wrap);
  });
}

function flash(node, msg) {
  node.textContent = msg;
  node.classList.add("warn");
  clearTimeout(flash.t);
  flash.t = setTimeout(() => {
    node.textContent = "";
    node.classList.remove("warn");
  }, 2600);
}

function setCount(n) {
  const ids = NAMES.slice(0, n).map((name, i) => state.nodeIds[i] || name);
  // Keep any custom names already typed, then re-seed the starter web so the
  // assignments always match the current group.
  state.nodeIds = ids.slice(0, n);
  while (state.nodeIds.length < n) state.nodeIds.push(nextName());
  state.edges = seedEdges(state.nodeIds);
  state.root = state.nodeIds[0];
  state.nodes = new Map();
  el("count-out").textContent = String(n);
}

function showStep(n) {
  state.step = n;
  for (const panel of document.querySelectorAll("[data-panel]")) {
    panel.hidden = +panel.dataset.panel !== n;
  }
  for (const li of document.querySelectorAll("#steps li")) {
    const s = +li.dataset.step;
    li.classList.toggle("current", s === n);
    li.classList.toggle("done", s < n);
  }
  el("wiz-back").disabled = n === 1;
  el("wiz-next").textContent = n === 3 ? "Build the graph" : "Next";
  el("wiz-hint").textContent = "";
  el("wiz-hint").classList.remove("warn");

  if (n === 2) {
    rebuildNodes();
    buildMatrix(el("wizard-matrix"), () => {});
  }
}

function finishWizard() {
  // Move the live parameter controls into the sidebar rather than duplicating
  // them, so there is only ever one source of truth for each value.
  el("param-slot").appendChild(el("param-block"));

  state.started = true;
  el("wizard").hidden = true;
  el("main").hidden = false;
  el("restart").hidden = false;

  rebuildNodes();
  refreshRootOptions();
  recompute({ relayout: true });
}

function restartWizard() {
  el("wizard").querySelector('[data-panel="3"]').appendChild(el("param-block"));
  state.started = false;
  el("main").hidden = true;
  el("restart").hidden = true;
  el("wizard").hidden = false;
  state.distrusted.clear();
  showStep(1);
}

function wireWizard() {
  el("count").addEventListener("input", (e) => {
    setCount(+e.target.value);
    renderNameFields();
  });

  el("wiz-back").addEventListener("click", () => {
    if (state.step > 1) showStep(state.step - 1);
  });

  el("wiz-next").addEventListener("click", () => {
    if (state.step === 2 && state.edges.length === 0) {
      flash(el("wiz-hint"), "Add at least one trust assignment to continue.");
      return;
    }
    if (state.step < 3) showStep(state.step + 1);
    else finishWizard();
  });

  el("restart").addEventListener("click", restartWizard);
}

/* ---------------------------------------------------------- interaction --- */

function wireInteractions() {
  const svg = el("graph");
  const tip = el("tooltip");
  let drag = null;
  let moved = false;

  const point = (evt) => {
    const r = svg.getBoundingClientRect();
    return { x: evt.clientX - r.left, y: evt.clientY - r.top };
  };

  svg.addEventListener("pointerdown", (evt) => {
    const id = evt.target.dataset?.id;
    if (!id) return;
    drag = state.nodes.get(id);
    moved = false;
    svg.setPointerCapture(evt.pointerId);
    svg.classList.add("dragging");
  });

  svg.addEventListener("pointermove", (evt) => {
    const p = point(evt);
    if (drag) {
      moved = true;
      drag.x = p.x;
      drag.y = p.y;
      drag.pinned = true;
      render();
      return;
    }
    const id = evt.target.dataset?.id;
    if (id) {
      const rank = state.rankings[id];
      const bits = [id];
      if (id === state.root) bits.push("trust source");
      else if (state.distrusted.has(id)) bits.push("distrusted");
      else bits.push(rank ? `rank ${rank.toFixed(4)}` : "no trust");
      tip.textContent = bits.join(" · ");
      tip.hidden = false;
      tip.style.left = `${p.x + 14}px`;
      tip.style.top = `${p.y - 6}px`;
    } else {
      tip.hidden = true;
    }
  });

  const endDrag = (evt) => {
    if (drag && !moved && drag.id !== state.root) {
      const id = drag.id;
      if (state.distrusted.has(id)) state.distrusted.delete(id);
      else state.distrusted.add(id);
      recompute();
    }
    drag = null;
    svg.classList.remove("dragging");
    if (evt?.pointerId != null && svg.hasPointerCapture(evt.pointerId)) {
      svg.releasePointerCapture(evt.pointerId);
    }
  };

  svg.addEventListener("pointerup", endDrag);
  svg.addEventListener("pointercancel", endDrag);
  svg.addEventListener("pointerleave", () => {
    tip.hidden = true;
  });

  el("root").addEventListener("change", (e) => {
    state.root = e.target.value;
    state.distrusted.delete(state.root);
    recompute({ relayout: true });
  });

  el("reset").addEventListener("click", () => {
    state.distrusted.clear();
    recompute();
  });

  el("add-node").addEventListener("click", () => {
    state.nodeIds = [...state.nodeIds, nextName()];
    rebuildNodes();
    refreshRootOptions();
    recompute({ relayout: true });
  });

  const toggle = el("theme-toggle");
  const label = toggle.querySelector("[data-theme-label]");
  const prefersDark = matchMedia("(prefers-color-scheme: dark)");
  const isDark = () =>
    document.documentElement.dataset.theme === "dark" ||
    (!document.documentElement.dataset.theme && prefersDark.matches);
  const sync = () => {
    label.textContent = isDark() ? "Light" : "Dark";
  };
  toggle.addEventListener("click", () => {
    document.documentElement.dataset.theme = isDark() ? "light" : "dark";
    sync();
    if (state.started) render();
  });
  prefersDark.addEventListener("change", sync);
  sync();

  let resizeTimer;
  addEventListener("resize", () => {
    clearTimeout(resizeTimer);
    resizeTimer = setTimeout(() => recompute({ relayout: true }), 150);
  });
}

/* ------------------------------------------------------------------ init -- */

async function init() {
  try {
    await loadWasm();
  } catch (e) {
    el("boot").textContent = `Failed to load WebAssembly: ${e.message}`;
    return;
  }

  state.ready = true;
  el("boot").hidden = true;
  el("wizard").hidden = false;

  buildParamBlock();
  wireWizard();
  wireInteractions();

  el("count").value = 6;
  setCount(6);
  renderNameFields();
  showStep(1);
}

init();
