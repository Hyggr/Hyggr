# services.hyggr: a Hyggr instance on NixOS. The Go server and Synapse as
# systemd services, both on the host's PostgreSQL, and the site for Caddy.
#
# It follows the compose setup rather than repeating it:
#   - Synapse starts with synapse/homeserver.yaml and synapse/prod.yaml from the
#     package, plus a file of its own for what differs here (paths, listener,
#     database, server name), so Synapse settings are only kept in synapse/.
#   - The Caddy site is caddy/site.caddy with this host's addresses swapped in.
#   - The Go server gets the same HYGGR_* settings as in compose.prod.yml; a new
#     one that has no default must be added below (the VM test, nix/test.nix,
#     fails without it).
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
  inherit (lib)
    mkEnableOption
    mkIf
    mkOption
    optional
    types
    ;
  cfg = config.services.${name};
  synapseName = "${name}-synapse";

  # Where Caddy and the Go server reach the two services.
  reach =
    if cfg.listenAddress == "0.0.0.0" then
      "127.0.0.1"
    else if cfg.listenAddress == "::" then
      "::1"
    else
      cfg.listenAddress;
  # "address:port", with an IPv6 address in brackets.
  hostPort = addr: port: (if lib.hasInfix ":" addr then "[${addr}]" else addr) + ":${toString port}";

  # caddy/site.caddy, with the compose names replaced. A replaced text that's
  # missing fails the build, so the two setups can't quietly drift apart.
  site =
    let
      text = builtins.readFile ../caddy/site.caddy;
      swaps = {
        "hyggr:3000" = hostPort reach cfg.port;
        "synapse:8008" = hostPort reach cfg.synapsePort;
        "root * /srv" = "root * ${cfg.package}/share/hyggr/web";
      };
      missing = builtins.filter (from: !lib.hasInfix from text) (builtins.attrNames swaps);
    in
    if missing != [ ] then
      throw "services.${name}: caddy/site.caddy no longer contains ${lib.concatStringsSep ", " missing}; update nix/module.nix"
    else
      builtins.replaceStrings (builtins.attrNames swaps) (builtins.attrValues swaps) text;

  smtpOn = cfg.smtp.host != null;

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
          bind_addresses = [ cfg.listenAddress ];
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

  synapseArgs = lib.escapeShellArgs (
    [
      "-c"
      "${cfg.package}/share/hyggr/synapse/homeserver.yaml"
      "-c"
      "${cfg.package}/share/hyggr/synapse/prod.yaml"
      "-c"
      "${synapseConfig}"
    ]
    ++ optional smtpOn "-c"
    ++ optional smtpOn "/run/${synapseName}/email.json"
  );

  # Hardening shared by both services.
  hardening = {
    DynamicUser = true;
    NoNewPrivileges = true;
    ProtectSystem = "strict";
    ProtectHome = true;
    PrivateTmp = true;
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

    listenAddress = mkOption {
      type = types.str;
      default = "127.0.0.1";
      description = "Address the Go server and Synapse listen on.";
    };

    port = mkOption {
      type = types.port;
      default = 3000;
      description = "Port of the Go server.";
    };

    synapsePort = mkOption {
      type = types.port;
      default = 8008;
      description = "Port of Synapse's client and federation listener.";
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

    botUsername = mkOption {
      type = types.str;
      default = "hyggrbot";
      description = "Localpart of the bot that creates event rooms.";
    };

    environment = mkOption {
      type = types.attrsOf types.str;
      default = { };
      description = "More environment variables for the Go server (HYGGR_*).";
    };

    smtp = {
      host = mkOption {
        type = types.nullOr types.str;
        default = null;
        description = "SMTP server Synapse sends account emails through; null sends none.";
      };
      port = mkOption {
        type = types.port;
        default = 587;
        description = "SMTP port (465: TLS from the start, otherwise STARTTLS).";
      };
      user = mkOption {
        type = types.nullOr types.str;
        default = null;
        description = "SMTP user name.";
      };
      passwordFile = mkOption {
        type = types.nullOr types.path;
        default = null;
        description = "File with the SMTP password.";
      };
      from = mkOption {
        type = types.str;
        default = "noreply@${cfg.domain}";
        defaultText = lib.literalExpression ''"noreply@''${domain}"'';
        description = "Sender address of the emails.";
      };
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
    # --- PostgreSQL: a database each ------------------------------------------

    services.postgresql = {
      enable = true;
      ensureDatabases = [ name ];
      ensureUsers = [
        {
          inherit name;
          ensureDBOwnership = true;
        }
      ];
    };

    # Synapse needs C collation, which ensureDatabases can't set.
    systemd.services."${synapseName}-db" = {
      description = "PostgreSQL database for ${synapseName}";
      requiredBy = [ "${synapseName}.service" ];
      before = [ "${synapseName}.service" ];
      after = [ "postgresql.service" ];
      requires = [ "postgresql.service" ];
      path = [ config.services.postgresql.package ];
      serviceConfig = {
        Type = "oneshot";
        RemainAfterExit = true;
        User = "postgres";
      };
      script = ''
        if [ "$(psql -tAc "SELECT 1 FROM pg_roles WHERE rolname = '${synapseName}'")" != 1 ]; then
          createuser ${synapseName}
        fi
        if [ "$(psql -tAc "SELECT 1 FROM pg_database WHERE datname = '${synapseName}'")" != 1 ]; then
          createdb --owner=${synapseName} --template=template0 --encoding=UTF8 \
            --lc-collate=C --lc-ctype=C ${synapseName}
        fi
      '';
    };

    # --- Synapse ----------------------------------------------------------------

    systemd.services.${synapseName} = {
      description = "Synapse for ${name}";
      wantedBy = [ "multi-user.target" ];
      after = [
        "network-online.target"
        "postgresql.service"
      ];
      wants = [ "network-online.target" ];
      path = [ pkgs.jq ];
      # The email settings, which have to hold the password itself (Synapse
      # reads no password file), and the signing key on the first start. The
      # email file comes first: synapseArgs names it, so Synapse needs it to
      # generate the key.
      preStart =
        lib.optionalString smtpOn ''
          pass=""
          [ -e "$CREDENTIALS_DIRECTORY/smtp-pass" ] && pass="$(< "$CREDENTIALS_DIRECTORY/smtp-pass")"
          (umask 077; jq -n --arg pass "$pass" --argjson base ${
            lib.escapeShellArg (
              builtins.toJSON {
                email = {
                  smtp_host = cfg.smtp.host;
                  smtp_port = cfg.smtp.port;
                  force_tls = cfg.smtp.port == 465;
                  require_transport_security = cfg.smtp.port != 465;
                  notif_from = "Hyggr <${cfg.smtp.from}>";
                  app_name = "Hyggr";
                  client_base_url = "https://${cfg.domain}/";
                }
                // lib.optionalAttrs (cfg.smtp.user != null) { smtp_user = cfg.smtp.user; };
              }
            )
          } '$base | .email.smtp_pass = $pass' > /run/${synapseName}/email.json)
        ''
        + ''
          [ -f /var/lib/${synapseName}/signing.key ] ||
            ${pkgs.matrix-synapse}/bin/synapse_homeserver ${synapseArgs} --generate-keys
        '';
      serviceConfig = hardening // {
        ExecStart = "${pkgs.matrix-synapse}/bin/synapse_homeserver ${synapseArgs}";
        StateDirectory = synapseName;
        RuntimeDirectory = synapseName;
        LoadCredential = [
          "shared-secret:${cfg.sharedSecretFile}"
        ]
        ++ optional (cfg.smtp.passwordFile != null) "smtp-pass:${cfg.smtp.passwordFile}";
      };
    };

    # --- The Go server ------------------------------------------------------------

    systemd.services.${name} = {
      description = "Hyggr server (${name})";
      wantedBy = [ "multi-user.target" ];
      # postgresql.target: after ensureDatabases/ensureUsers have run.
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
        HYGGR_ADDR = hostPort cfg.listenAddress cfg.port;
        HYGGR_SERVER_NAME = cfg.serverName;
        HYGGR_PUBLIC_URL = "https://${cfg.domain}";
        HYGGR_HOMESERVER_URL = "http://${hostPort reach cfg.synapsePort}";
        # The user is named: the static binary can't look up its dynamic user.
        HYGGR_DATABASE_URL = "postgres://${name}@/${name}?host=/run/postgresql";
        HYGGR_BOT_USERNAME = cfg.botUsername;
      }
      // cfg.environment;
      script = ''
        HYGGR_SHARED_SECRET="$(< "$CREDENTIALS_DIRECTORY/shared-secret")"
        export HYGGR_SHARED_SECRET
        exec ${cfg.package}/bin/hyggr
      '';
      serviceConfig = hardening // {
        User = name;
        LoadCredential = [ "shared-secret:${cfg.sharedSecretFile}" ];
      };
    };

    services.caddy = mkIf cfg.configureCaddy {
      enable = true;
      virtualHosts.${cfg.domain}.extraConfig = site;
    };
  };
}
