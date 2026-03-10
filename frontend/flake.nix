{
  description = "Flake for NestJS developement";
  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    { nixpkgs, flake-utils, ... }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = import nixpkgs {
          inherit system;
          config = {
            allowUnfree = false;
          };
        };
      in
      {
        devShells.default = pkgs.mkShell {
          buildInputs = [
            pkgs.nodejs_24
            pkgs.bun

            pkgs.yazi
            pkgs.lynx
            pkgs.tmux
            pkgs.htop

            pkgs.git
            pkgs.curl
            pkgs.wget
            pkgs.jq

            pkgs.ripgrep
            pkgs.fd
            pkgs.gat
            pkgs.fzf

            pkgs.disko
          ];
        };
      }
    );
}
