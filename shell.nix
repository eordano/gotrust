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
  mkGoEnv ? pkgs.mkGoEnv,
  gomod2nix ? pkgs.gomod2nix,
}: let
  goEnv = mkGoEnv {pwd = ./.;};
in
  pkgs.mkShell {
    packages = [
      goEnv
      gomod2nix
    ];

    shellHook = ''
      echo "Go development environment loaded"
      echo "Go version: $(${pkgs.go}/bin/go version)"
      export GOPATH=$HOME/.go
      # export GOOS=js
      # export GOARCH=wasm
      export PATH=${pkgs.go}/bin/go:$PATH

      if [[ $(ps -o command= -p "$PPID" | awk '{print $1}') != 'fish' ]]
      then
          exec fish -l
      fi
    '';
  }
