{pkgs}:
# The wasm target imports nothing outside the standard library and this module,
# so it needs neither vendoring nor module downloads. A plain stdenv derivation
# avoids buildGoModule's dependency machinery and its js/wasm check phase,
# which cannot run the resulting binary anyway.
pkgs.stdenv.mkDerivation {
  pname = "trustnet-wasm";
  version = "0.1";
  src = ./.;

  nativeBuildInputs = [pkgs.go];

  buildPhase = ''
    runHook preBuild

    export HOME=$TMPDIR
    export GOCACHE=$TMPDIR/go-cache
    export GOFLAGS=-mod=mod
    export GOPROXY=off

    GOOS=js GOARCH=wasm go build \
      -trimpath -ldflags="-s -w" \
      -o main.wasm ./wasm/trustnet

    runHook postBuild
  '';

  installPhase = ''
    runHook preInstall

    mkdir -p $out/share/trustnet-web
    cp main.wasm $out/share/trustnet-web/
    cp web/index.html web/about.html web/main.js web/style.css \
      $out/share/trustnet-web/
    # Shipped with the toolchain; must match the Go version that built the
    # module, so it is copied rather than vendored into the repo.
    cp ${pkgs.go}/share/go/lib/wasm/wasm_exec.js $out/share/trustnet-web/

    runHook postInstall
  '';

  meta = {
    description = "TrustNet compiled to WebAssembly, with its demo page";
  };
}
