{
  description = "gomtg - A command-line tool for building and analyzing Magic: The Gathering decks.";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable-small";
    flake-utils.url = "github:numtide/flake-utils";
    gomod2nix = {
      url = "github:nix-community/gomod2nix";
      inputs.nixpkgs.follows = "nixpkgs";
      inputs.flake-utils.follows = "flake-utils";
    };
    nur.url = "github:nix-community/NUR";
  };

  outputs = {
    self,
    nixpkgs,
    flake-utils,
    gomod2nix,
    nur,
    ...
  }:
    flake-utils.lib.eachDefaultSystem (
      system: let
        pkgs = import nixpkgs {
          inherit system;
          overlays = [gomod2nix.overlays.default nur.overlays.default];
          config.allowUnfreePredicate = pkg: builtins.elem (pkgs.lib.getName pkg) ["goreleaser-pro"];
        };
        lib = pkgs.lib;
        version =
          if (self ? shortRev)
          then self.shortRev
          else "dev";
      in {
        # The one gomod2nix for the dev shell, mise, and CI. Exported here so that it
        # runs with this flake's Go; `nix run --inputs-from .` would use an older one.
        packages.gomod2nix = gomod2nix.packages.${system}.default;

        packages.default = pkgs.buildGoApplication {
          pname = "gomtg";
          inherit version;

          src = lib.fileset.toSource {
            root = ./.;
            fileset = lib.fileset.unions [
              ./go.mod
              ./go.sum
              ./gomod2nix.toml
              # The .sql files are embedded in the binary.
              (lib.fileset.fileFilter (file: lib.hasSuffix ".go" file.name || lib.hasSuffix ".sql" file.name) ./.)
            ];
          };

          modules = ./gomod2nix.toml;

          subPackages = ["."];

          ldflags = [
            "-s"
            "-w"
            "-X github.com/asphaltbuffet/gomtg/internal/version.Version=${version}"
          ];

          meta = with lib; {
            description = "A command-line tool for building and analyzing Magic: The Gathering decks.";
            homepage = "https://github.com/asphaltbuffet/gomtg";
            license = licenses.mit;
            mainProgram = "gomtg";
          };
        };

        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            go
            jujutsu
            jjui
            mise
            ripgrep
            fd
            sd
            gopls
            nixd
            pkgs.nur.repos.goreleaser.goreleaser-pro
            self.packages.${system}.gomod2nix
            gh
          ];

          shellHook = ''
            mise trust --all
          '';
        };
      }
    )
    // {
      overlays.default = final: prev: {
        gomtg = self.packages.${prev.system}.default;
      };
    };
}
