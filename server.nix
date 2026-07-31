{
  pkgs ? (
    let
      inherit (builtins) fetchTree fromJSON readFile;
      inherit ((fromJSON (readFile ./flake.lock)).nodes) nixpkgs gomod2nix;
    in
      import (fetchTree nixpkgs.locked) {
        overlays = [
          (import "${fetchTree gomod2nix.locked}/overlay.nix")
        ];
      }
  ),
  buildGoApplication ? pkgs.buildGoApplication,
}:
buildGoApplication {
  pname = "server";
  version = "0.1";
  subPackages = ["cmd/server"];
  pwd = ./.;
  src = ./.;
  modules = ./gomod2nix.toml;

  # -s -w drop the symbol table and DWARF data, which are dead weight for a
  # deployed binary and account for most of its size.
  ldflags = ["-s" "-w"];

  meta = {
    description = "WebSocket server for the trustnet demo";
    mainProgram = "server";
  };
}
