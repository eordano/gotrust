{pkgs}:
(pkgs.buildGoModule {
  pname = "wasm";
  version = "0.1";
  subPackages = ["wasm/trustnet"];
  vendorHash = null;
  src = ./.;
})
.overrideAttrs (old:
    old
    // {
      GOARCH = "wasm";
      GOOS = "js";
    })
