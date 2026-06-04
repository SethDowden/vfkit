{
  description = "vfkit - command-line tool to start VMs using macOS Virtualization Framework";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachSystem [ "aarch64-darwin" "x86_64-darwin" ] (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        packages.default = pkgs.buildGoModule {
          pname = "vfkit";
          version = self.shortRev or "dev";
          src = self;
          vendorHash = null;

          ldflags = [
            "-X github.com/crc-org/vfkit/pkg/cmdline.gitVersion=${self.shortRev or "dev"}"
          ];

          preBuild = ''
            export CGO_ENABLED=1
            export CGO_CFLAGS="-mmacosx-version-min=13.0"
          '';

          subPackages = [ "cmd/vfkit" ];

          meta = with pkgs.lib; {
            description = "Command-line tool to start VMs using the macOS Virtualization Framework";
            homepage = "https://github.com/crc-org/vfkit";
            license = licenses.asl20;
            platforms = platforms.darwin;
          };
        };

        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            go
            golangci-lint
            qemu
            git
          ];

          # CGO uses the system Xcode SDK for macOS-specific frameworks
          # (Virtualization.framework, IOKit, etc.) — no nix framework deps needed
          CGO_ENABLED = "1";
          CGO_CFLAGS = "-mmacosx-version-min=13.0";

          shellHook = ''
            echo "vfkit dev environment"
            echo "  make             build vfkit (universal binary)"
            echo "  make test-unit   run unit tests"
            echo "  make lint        run golangci-lint"
            echo "  make clean       remove build artifacts"
          '';
        };
      });
}
