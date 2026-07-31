# trustnet

A Go implementation of the **Appleseed** trust metric (Ziegler & Lausen, 2004)
for computing transitive trust over a weighted, directed graph.

Given a root participant and a set of trust assignments, the library answers:
*given who I trust directly, and who they trust in turn, who should I trust?*
It is intended for local trust — the ranking is always computed relative to a
specific root, not as a global reputation score.

The library compiles to WebAssembly, so the same ranking code runs in Go
services and in the browser.

## How it works

Trust assignments form a directed graph with weights in `(0, 1]`:

```
a --0.75--> b --0.50--> d
 \                       
  --0.50--> c --0.50--> e
```

Two cases are handled differently:

**First-order graphs.** If nobody the root trusts extends trust onward, there
is nothing to propagate. The direct edge weights *are* the ranking, and the
Appleseed machinery is skipped entirely.

**Everything else.** Energy is injected at the root and flows along the edges.
Each node retains a `1 - spreadingFactor` share as its trust score and passes
the rest on, divided in proportion to its outgoing edge weights. The root pools
nothing and forwards everything it receives. Each newly reached node gets a
back-propagating edge to the root, which bounds the energy in circulation and
lets the iteration converge. Propagation stops when no node's score moves by
more than the convergence threshold, or at `MaxIterations`.

The consequences are the ones you would want: trust decays with distance, a
node reached by two independent trusted paths outranks one reached by a single
path, and nodes unreachable from the root never enter the ranking at all.

**Selecting the "most trusted".** Rather than a fixed cutoff, `GetMostTrusted`
clusters the scores using an exact 1-D k-means (Jenks natural breaks) into
three groups and keeps the top two, so the cutoff adapts to the shape of the
distribution. A synthetic zero-rank sentinel is added before clustering, so a
set of uniformly high scores still has a low group to contrast against.
Anyone the root trusts directly is always included, whatever the clustering
decides.

## Layout

| Path | Contents |
| --- | --- |
| `pkg/trustnet` | The library: graph, Appleseed propagation, cluster-based selection |
| `wasm/trustnet` | `syscall/js` bindings exposing the library to the browser |
| `web/` | The interactive demo — a three-step tutorial, then the graph, both trust matrices, and an about page |
| `cmd/server` | WebSocket server — scaffolding, see *Status* below |
| `.github/` | Pages workflow, and the script that verifies the built artifact |
| `*.nix` | Flake providing both packages and a dev shell |

## The demo

The demo opens as a short tutorial: name the participants, fill in who trusts
whom, choose the propagation parameters, and it drops you into the live view.
From there the graph is laid out as concentric rings of hop distance from the
trust source — which is what Appleseed's energy decay is measured against — and
two matrices sit below it:

- **Assigned trust**, editable, with the cells anyone explicitly set highlighted.
  The diagonal shows the identity but is never fed to Appleseed: a self-edge
  would siphon off a share of that participant's outgoing energy.
- **Derived peer-to-peer trust**, one Appleseed pass per participant as their
  own trust source, so you can read every subjective viewpoint at once.

Rows whose graph turns out to be first-order are marked, because those bypass
Appleseed and report raw edge weights on a different scale.

## Usage

```go
tn := trustnet.NewTrustNet(trustnet.TrustNetOpts{Threshold: 0.5})

err := tn.Load("alice", []trustnet.TrustAssignment{
    {Src: "alice", Dst: "bob", Weight: 0.75},
    {Src: "alice", Dst: "carol", Weight: 0.50},
    {Src: "bob", Dst: "dave", Weight: 0.75},
}, nil /* distrusted */)
if err != nil {
    return err
}

tn.GetMostTrusted() // []string, ranked, highest first
tn.GetRankings()    // map[string]float64 of every non-zero score
tn.GetAllTrusted()  // root plus everyone with non-zero trust
```

The third argument to `Load` is a distrust list. Those participants are removed
before propagation, along with every assignment they made — distrusting someone
discards their opinions, it does not merely zero their score.

`TrustNetOpts` zero values fall back to the documented defaults:

| Field | Default | Meaning |
| --- | --- | --- |
| `Threshold` | `0` | Weight at or above which a direct edge counts as high trust |
| `InitialEnergy` | `1.0` | Trust injected at the root |
| `SpreadingFactor` | `0.85` | Share of incoming trust a node passes on |
| `Convergence` | `0.0001` | Per-node change below which propagation stops |
| `MaxIterations` | `1000` | Hard cap on propagation rounds |

To run Appleseed directly, without the first-order shortcut or the clustering:

```go
rankings, graph, reached, err := trustnet.Trust(
    "alice", assignments, 1.0 /* energy */, 0.85 /* spreading */, 0.0001 /* threshold */)
```

Note that `Trust` returns the graph *as mutated by back-propagation* — it
contains edges that were not in your input. `TrustNet.Load` keeps its own
unmutated graph, so `tn.Graph` reflects what you passed in.

## Building

With nix:

```sh
nix build .#server   # WebSocket server binary
nix build .#wasm     # main.wasm + wasm_exec.js + demo page, under share/trustnet-web
nix develop          # dev shell with the Go toolchain and gomod2nix
```

Without nix:

```sh
go test ./pkg/...
go build ./cmd/server

GOOS=js GOARCH=wasm go build -o web/main.wasm ./wasm/trustnet
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/
```

`wasm_exec.js` ships with the Go toolchain and must match the version that
compiled the module, so it is copied at build time rather than committed. On
Go 1.24 and later it lives in `lib/wasm/`; older toolchains put it in
`misc/wasm/`.

The wasm bindings register these on `globalThis`:

| Function | Returns |
| --- | --- |
| `createTrustNet(threshold)` | instance handle |
| `createTrustNetWithOpts({threshold, initialEnergy, spreadingFactor, convergence, maxIterations})` | instance handle; omitted fields take the library defaults |
| `loadTrustNet(handle, rootID, assignments, distrusted)` | `true`, or an error string |
| `getMostTrusted(handle)` | array of ids, highest first |
| `getRankings(handle)` | object of id → rank |
| `getAllTrusted(handle)` | array including the root |
| `isFirstOrder(handle)` | boolean |
| `deleteTrustNet(handle)` | `true` |

Instances are held in a map on the Go side, so `deleteTrustNet` is required to
avoid leaking them; calling anything with a released handle returns an error
string rather than silently reusing it.

## Publishing

`.github/workflows/pages.yml` builds the wasm target, assembles `web/` plus
`wasm_exec.js` into a `site/` directory, and deploys it to GitHub Pages on every
push to `main`. All asset paths are relative, so it works from a project
subpath.

The workflow gates the deploy on `go test`, `go vet`, and
`.github/scripts/check-wasm.js`, which loads the assembled artifact under Node
and checks that the bindings register and that the ranks still match the values
published in the thesis. A broken build does not reach the site.

## Performance

The ranking path is `O(k·n²)` in the clustering step and `O(rounds · edges)` in
propagation. Benchmarks are in `pkg/trustnet/bench_test.go`:

```sh
go test -bench=. ./pkg/trustnet
```

## Status

This is a young codebase, and some of it is scaffolding rather than finished
work. Specifically:

- **`cmd/server` is not wired to the library.** It is a WebSocket echo server
  that reflects messages back with a `Server received:` prefix. It does not
  import `pkg/trustnet`. Its `CheckOrigin` accepts every origin, which is fine
  for a local demo and not fine for anything reachable.
- **The clustering assumes ranks are meaningfully separated.** With very few
  participants, or scores that are nearly identical, "top two of three
  clusters" is a blunt instrument.
- **There is no persistence, no incremental update, and no concurrency
  control.** `Load` recomputes from scratch, and a `TrustNet` must not be used
  from multiple goroutines while loading.

## Provenance and licensing

This is a Go port of **TrustNet** by Alexander Cobleigh (cblgh), from the 2020
Lund University thesis *TrustNet: Trust-based Moderation*. The API shape and
several function names carry over directly from the original.

Because a derivative of an AGPL work inherits its terms, this repository is
licensed **AGPL-3.0-or-later** — the full text is in [LICENSE](LICENSE), and
every source file carries an SPDX identifier.

Copyright © 2026 Esteban Ordano. Original TrustNet implementation copyright
© 2020 Alexander Cobleigh.

One obligation is easy to miss: **§13 requires that anyone interacting with the
program over a network be offered its corresponding source.** The demo is
served over the web, so its header carries a *Source* link. Keep that link
working — and pointing at the actual deployed revision — if you fork or
redeploy it.

Correctness is checked against the source material:
`pkg/trustnet/appleseed_paper_test.go` reproduces the trust ranks published in
the thesis (Table 6.3) to within 1e-9, and asserts the energy-conservation
invariant the thesis recommends as a bug check — after convergence the ranks
must sum back to the initial energy, minus only the convergence residue.

## References

- Ziegler & Lausen, *Propagation Models for Trust and Distrust in Social
  Networks* (2004) — the Appleseed metric.
- Wang & Song, *Ckmeans.1d.dp: Optimal k-means Clustering in One Dimension by
  Dynamic Programming* (2011) — the clustering used for group selection.
