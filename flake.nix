{
  description = "A basic flake with a shell";
  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-25.11";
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
            pkgs.yazi
            pkgs.lynx
            pkgs.tmux
            pkgs.htop

            pkgs.git
            pkgs.curl
            pkgs.wget
            pkgs.jq
            pkgs.yq-go

            pkgs.ripgrep
            pkgs.fd
            pkgs.gat
            pkgs.fzf

            pkgs.disko

            pkgs.pandoc
            pkgs.pandoc-acro
            pkgs.pandoc-ext-diagram
            # pkgs.pandoc-lua-filters
            # pkgs.pandoc-plantuml-filter
            # pkgs.mermaid-filter

            pkgs.jre_headless

            pkgs.antiword
            pkgs.python313Packages.docx2txt
            pkgs.plantuml
            pkgs.mermaid-cli
            pkgs.graphviz
            pkgs.poppler-utils
            (pkgs.python3.withPackages (python-pkgs: [
              python-pkgs.pip
              python-pkgs.pdfplumber
              python-pkgs.python-docx
              python-pkgs.lxml
              python-pkgs.pymupdf
            ]))
            pkgs.python313Packages.pdfplumber
            pkgs.python313Packages.python-docx
            pkgs.python313Packages.lxml
            pkgs.python313Packages.pymupdf
          ];
        };
      }
    );
}
