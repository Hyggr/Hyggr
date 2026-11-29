# services.hyggr: a Hyggr instance on NixOS. The Go server and Synapse as
# systemd services, both on the host's PostgreSQL, and the site for Caddy.
#
# It follows the compose setup rather than repeating it:
#   - Synapse starts with synapse/homeserver.yaml and synapse/prod.yaml from the
#     package, plus a file of its own for what differs here (paths, listener,
#     database, server name), so Synapse settings are only kept in synapse/.
#   - The Caddy site imports caddy/site.caddy with this host's addresses.
#   - The Go server gets the same HYGGR_* settings as in compose.prod.yml; a new
#     one that has no default must be added below (the VM test, nix/test.nix,
#     fails without it). Settings for one host can go in its
#     systemd.services.<name>.environment.
#
# Use it as nixosModules.default, or lib.mkModule { name = "…"; } for an instance
# with other names (services.<name>, its units, users and databases), e.g. next
# to another Hyggr on the same host.
self:
{
  name ? "hyggr",
}:
{
  config,
  lib,
  pkgs,
  ...
}:
let
  inherit (lib) mkEnableOption mkIf mkOption types;
  cfg = config.services.${name};
  synapseName = "${name}-synapse";

  site = ''
    import ${../caddy/site.caddy} 127.0.0.1:${toString cfg.port} 127.0.0.1:${toString cfg.synapsePort} ${cfg.package}/share/hyggr/web
  '';

  # What Synapse needs differently from the compose setup. A later config file
  # replaces a top-level key of an earlier one whole.
  synapseConfig = pkgs.writeText "${synapseName}.json" (
    builtins.toJSON {
      server_name = cfg.serverName;
      public_baseurl = "https://${cfg.domain}/";
      pid_file = "/run/${synapseName}/homeserver.pid";
      signing_key_path = "/var/lib/${synapseName}/signing.key";
      media_store_path = "/var/lib/${synapseName}/media_store";
      listeners = [
        {
          port = cfg.synapsePort;
          bind_addresses = [ "127.0.0.1" ];
          type = "http";
          tls = false;
          x_forwarded = true;
          resources = [
            {
              names = [
                "client"
                "federation"
              ];
            }
          ];
        }
      ];
      database = {
        name = "psycopg2";
        args = {
          host = "/run/postgresql";
          user = synapseName;
          database = synapseName;
        };
      };
      registration_shared_secret_path = "/run/credentials/${synapseName}.service/shared-secret";
    }
  );

  synapse = lib.escapeShellArgs [
    "${pkgs.matrix-synapse}/bin/synapse_homeserver"
    "-c"
    "${cfg.package}/share/hyggr/synapse/homeserver.yaml"
    "-c"
    "${cfg.package}/share/hyggr/synapse/prod.yaml"
    "-c"
    "${synapseConfig}"
  ];

  # For both services. DynamicUser already brings ProtectSystem=strict,
  # PrivateTmp and NoNewPrivileges.
  serviceDefaults = {
    DynamicUser = true;
    ProtectHome = true;
    PrivateDevices = true;
    ProtectKernelTunables = true;
    ProtectKernelModules = true;
    ProtectControlGroups = true;
    RestrictAddressFamilies = [
      "AF_INET"
      "AF_INET6"
      "AF_UNIX"
    ];
    RestrictNamespaces = true;
    LockPersonality = true;
    SystemCallArchitectures = "native";
    Restart = "on-failure";
    RestartSec = "5s";
  };
in
{
  options.services.${name} = {
    enable = mkEnableOption "Hyggr, an event planner on Matrix";

    package = mkOption {
      type = types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.hyggr;
      defaultText = lib.literalExpression "hyggr.packages.\${system}.hyggr";
      description = "The Hyggr package.";
    };

    domain = mkOption {
      type = types.str;
      example = "hyggr.example.org";
      description = "Where people open Hyggr: https://<domain>.";
    };

    serverName = mkOption {
      type = types.str;
      default = cfg.domain;
      defaultText = lib.literalExpression "domain";
      description = ''
        The Matrix server name, the part after the colon in user and room IDs. It
        can never change once accounts exist. If it isn't `domain`, that domain
        must serve /.well-known/matrix/server and /client pointing here.
      '';
    };

    port = mkOption {
      type = types.port;
      default = 3000;
      description = "Loopback port of the Go server.";
    };

    synapsePort = mkOption {
      type = types.port;
      default = 8008;
      description = "Loopback port of Synapse's client and federation listener.";
    };

    sharedSecretFile = mkOption {
      type = types.path;
      example = "/run/agenix/hyggr-shared-secret";
      description = ''
        File with Synapse's registration shared secret, which the Go server
        creates accounts with. The bot's and guests' passwords derive from it,
        so it can't change later. Make one with `openssl rand -hex 32`.
      '';
    };

    caddySite = mkOption {
      type = types.lines;
      readOnly = true;
      default = site;
      description = ''
        The site's Caddy directives, for serving it yourself (configureCaddy =
        false) with a certificate for `domain`.
      '';
    };

    configureCaddy = mkOption {
      type = types.bool;
      default = true;
      description = "Serve the site with services.caddy, as a virtual host for `domain`.";
    };
  };

  config = mkIf cfg.enable {
    services.postgresql = {
      enable = true;
      ensureDatabases = [ name ];
      ensureUsers = [
        {
          inherit name;
          ensureDBOwnership = true;
        }
        { name = synapseName; }
      ];
    };

    # Synapse's database needs C collation, which ensureDatabases can't set.
    systemd.services."${synapseName}-db" = {
      description = "PostgreSQL database for ${synapseName}";
      requiredBy = [ "${synapseName}.service" ];
      before = [ "${synapseName}.service" ];
      after = [ "postgresql.target" ];
      requires = [ "postgresql.service" ];
      path = [ config.services.postgresql.package ];
      serviceConfig = {
        Type = "oneshot";
        RemainAfterExit = true;
        User = "postgres";
      };
      script = ''
        if [ "$(psql -tAc "SELECT 1 FROM pg_database WHERE datname = '${synapseName}'")" != 1 ]; then
          createdb --owner=${synapseName} --template=template0 --encoding=UTF8 \
            --lc-collate=C --lc-ctype=C ${synapseName}
        fi
      '';
    };

    systemd.services.${synapseName} = {
      description = "Synapse for ${name}";
      wantedBy = [ "multi-user.target" ];
      after = [
        "network-online.target"
        "postgresql.target"
      ];
      wants = [ "network-online.target" ];
      preStart = ''
        [ -f /var/lib/${synapseName}/signing.key ] || ${synapse} --generate-keys
      '';
      serviceConfig = serviceDefaults // {
        ExecStart = synapse;
        StateDirectory = synapseName;
        RuntimeDirectory = synapseName;
        LoadCredential = [ "shared-secret:${cfg.sharedSecretFile}" ];
      };
    };

    systemd.services.${name} = {
      description = "Hyggr server (${name})";
      wantedBy = [ "multi-user.target" ];
      # postgresql.target: once ensureDatabases/ensureUsers have run.
      after = [
        "network-online.target"
        "postgresql.target"
        "${synapseName}.service"
      ];
      wants = [
        "network-online.target"
        "${synapseName}.service"
      ];
      environment = {
        HYGGR_ADDR = "127.0.0.1:${toString cfg.port}";
        HYGGR_SERVER_NAME = cfg.serverName;
        HYGGR_PUBLIC_URL = "https://${cfg.domain}";
        HYGGR_HOMESERVER_URL = "http://127.0.0.1:${toString cfg.synapsePort}";
        # The user is named: the static binary can't look up its dynamic user.
        HYGGR_DATABASE_URL = "postgres://${name}@/${name}?host=/run/postgresql";
      };
      script = ''
        HYGGR_SHARED_SECRET="$(< "$CREDENTIALS_DIRECTORY/shared-secret")"
        export HYGGR_SHARED_SECRET
        exec ${cfg.package}/bin/hyggr
      '';
      serviceConfig = serviceDefaults // {
        LoadCredential = [ "shared-secret:${cfg.sharedSecretFile}" ];
      };
    };

    services.caddy = mkIf cfg.configureCaddy {
      enable = true;
      virtualHosts.${cfg.domain}.extraConfig = site;
    };
  };
}
