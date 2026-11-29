# Hyggr for a NixOS server (nix/module.nix): the Go server (bin/hyggr), the web
# app's static build (share/hyggr/web) and Synapse's settings from synapse/
# (share/hyggr/synapse). One package, so they always update together. Built
# from the flake, which only sees files git tracks.
#
# hashes.json pins the Go modules and the web app's packages. CI keeps it up to
# date (mise run nix:hash), so changing dependencies needs nothing from you.
{
  lib,
  buildGoModule,
  go_1_27,
  stdenvNoCC,
  nodejs_26,
  pnpm_12,
  fetchPnpmDeps,
  pnpmConfigHook,
  runCommand,
}:
let
  hashes = lib.importJSON ./hashes.json;
  version = "0.1.0";

  server = (buildGoModule.override { go = go_1_27; }) {
    pname = "hyggr-server";
    inherit version;
    src = ../server;
    vendorHash = hashes.go;
    subPackages = [ "cmd/hyggr" ];
    env.CGO_ENABLED = 0;
    ldflags = [
      "-s"
      "-w"
    ];
    # CI runs the tests already, and some need PostgreSQL.
    doCheck = false;
  };

  web = stdenvNoCC.mkDerivation (finalAttrs: {
    pname = "hyggr-web";
    inherit version;
    src = ../web;
    nativeBuildInputs = [
      nodejs_26
      pnpm_12
      pnpmConfigHook
    ];
    pnpmDeps = fetchPnpmDeps {
      inherit (finalAttrs) pname version src;
      pnpm = pnpm_12;
      fetcherVersion = 5;
      hash = hashes.pnpm;
    };
    buildPhase = ''
      runHook preBuild
      pnpm build
      runHook postBuild
    '';
    installPhase = ''
      runHook preInstall
      cp -r dist $out
      runHook postInstall
    '';
  });
in
runCommand "hyggr-${version}"
  {
    passthru = { inherit server web; };
    meta = {
      description = "Hyggr: plan events with friends, on Matrix";
      mainProgram = "hyggr";
      platforms = lib.platforms.linux;
    };
  }
  ''
    mkdir -p $out/bin $out/share/hyggr
    ln -s ${server}/bin/hyggr $out/bin/hyggr
    ln -s ${web} $out/share/hyggr/web
    mkdir $out/share/hyggr/synapse
    cp ${../synapse/homeserver.yaml} $out/share/hyggr/synapse/homeserver.yaml
    cp ${../synapse/prod.yaml} $out/share/hyggr/synapse/prod.yaml
  ''
