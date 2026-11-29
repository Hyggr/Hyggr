{
  description = "Hyggr: the server package and a NixOS module to run an instance";

  inputs.nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];
      forAll = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAll (pkgs: rec {
        hyggr = pkgs.callPackage ./nix/package.nix { };
        default = hyggr;
      });

      # services.hyggr: the Go server and Synapse on the host's PostgreSQL, and
      # the site for Caddy. lib.mkModule names another instance (nix/module.nix).
      nixosModules.default = self.lib.mkModule { };
      lib.mkModule = import ./nix/module.nix self;

      # The package, and on x86_64 a VM test of the module (nix/test.nix).
      checks = forAll (
        pkgs:
        {
          package = self.packages.${pkgs.stdenv.hostPlatform.system}.hyggr;
        }
        // nixpkgs.lib.optionalAttrs (pkgs.stdenv.hostPlatform.system == "x86_64-linux") {
          vm = pkgs.testers.runNixOSTest (import ./nix/test.nix self);
        }
      );
    };
}
