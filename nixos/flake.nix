{
  description = "Aqua Package Manager for NixOS — the familiar Aqua experience, powered by Nix";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" "armv7l-linux" ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
      aquaModule = import ./module.nix { inherit self; };
    in {
      packages = forAllSystems (system:
        let
          pkgs = import nixpkgs { inherit system; };
          aqua = pkgs.stdenv.mkDerivation {
            pname = "aqua-nixos";
            version = "0.1.1";
            src = self;
            nativeBuildInputs = [ pkgs.go ];
            doCheck = true;
            checkPhase = ''
              runHook preCheck
              export GOCACHE="$TMPDIR/go-cache"
              go test ./...
              go vet ./...
              runHook postCheck
            '';
            buildPhase = ''
              runHook preBuild
              export GOCACHE="$TMPDIR/go-cache"
              go build -trimpath -ldflags "-s -w -X main.version=0.1.1" -o aqua .
              runHook postBuild
            '';
            installPhase = ''
              runHook preInstall
              install -Dm755 aqua "$out/bin/aqua"
              runHook postInstall
            '';
            meta = {
              description = "Aqua's themed package manager frontend for NixOS";
              homepage = "https://github.com/irahax/Aqua/tree/main/nixos";
              license = pkgs.lib.licenses.mit;
              mainProgram = "aqua";
              platforms = systems;
            };
          };
        in {
          default = aqua;
          aqua-nixos = aqua;
        });

      apps = forAllSystems (system: {
        default = {
          type = "app";
          program = "${self.packages.${system}.default}/bin/aqua";
        };
      });

      nixosModules = {
        default = aquaModule;
        aqua = aquaModule;
      };
    };
}
