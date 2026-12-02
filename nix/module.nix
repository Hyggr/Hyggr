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
# With autoDeploy, the services run from a Nix profile that a timer moves to each
# new commit whose CI passed (nix/deploy.sh); the host only rebuilds for changes
# to this module.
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
  dcfg = cfg.autoDeploy;
  synapseName = "${name}-synapse";
  # Where the services run from: the deploy profile, or the package itself.
  app = if dcfg.enable then dcfg.profile else "${cfg.package}";

  site = ''
    import ${../caddy/site.caddy} 127.0.0.1:${toString cfg.port} 127.0.0.1:${toString cfg.synapsePort} ${app}/share/hyggr/web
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
    "${app}/share/hyggr/synapse/homeserver.yaml"
    "-c"
    "${app}/share/hyggr/synapse/prod.yaml"
    "-c"
    "${synapseConfig}"
  ];

  # Synapse only takes the SMTP login in its config, so with `smtp` its email
  # settings are written at each start, from the credentials, to a file only
  # Synapse can read.
  emailConfig = "/run/${synapseName}/email.json";
  smtpCredentials = lib.optionals (cfg.smtp != null) [
    "smtp-user:${cfg.smtp.userFile}"
    "smtp-password:${cfg.smtp.passwordFile}"
  ];
  synapseStart =
    if cfg.smtp == null then
      synapse
    else
      pkgs.writeShellScript "${synapseName}-start" ''
        umask 077
        ${lib.getExe pkgs.jq} -n \
          --arg host ${lib.escapeShellArg cfg.smtp.host} \
          --argjson port ${toString cfg.smtp.port} \
          --arg from ${lib.escapeShellArg cfg.smtp.from} \
          --rawfile user "$CREDENTIALS_DIRECTORY/smtp-user" \
          --rawfile pass "$CREDENTIALS_DIRECTORY/smtp-password" \
          '{email: {
            smtp_host: $host,
            smtp_port: $port,
            smtp_user: ($user | rtrimstr("\n")),
            smtp_pass: ($pass | rtrimstr("\n")),
            require_transport_security: true,
            notif_from: "%(app)s <\($from)>",
            app_name: "Hyggr"
          }}' > ${emailConfig}
        exec ${synapse} -c ${emailConfig}
      '';

  deploy = pkgs.writeShellApplication {
    name = "${name}-deploy";
    runtimeInputs = [
      config.nix.package
      pkgs.coreutils
      pkgs.curl
      pkgs.diffutils
      pkgs.gnused
      pkgs.jq
      pkgs.systemd
    ];
    text = builtins.readFile ./deploy.sh;
  };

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
      description = "The Hyggr package (with autoDeploy, the version it starts from).";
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

    smtp = mkOption {
      default = null;
      description = ''
        The mail server for email: Synapse's links for confirming an email
        address and resetting a forgotten password, and the Go server's emails
        when an event's date or place changes. Without it no email is sent.
      '';
      type = types.nullOr (
        types.submodule {
          options = {
            host = mkOption {
              type = types.str;
              example = "smtp-relay.brevo.com";
              description = "The SMTP server, reached with STARTTLS.";
            };
            port = mkOption {
              type = types.port;
              default = 587;
              description = "The SMTP server's port.";
            };
            from = mkOption {
              type = types.str;
              example = "hyggr@example.org";
              description = "The sender address. The mail server must be allowed to send for its domain.";
            };
            userFile = mkOption {
              type = types.path;
              description = "File with the SMTP login.";
            };
            passwordFile = mkOption {
              type = types.path;
              description = "File with the SMTP password.";
            };
          };
        }
      );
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

    autoDeploy = {
      enable = mkEnableOption "deploying each new commit on `branch` whose CI passed, without a system rebuild";
      repository = mkOption {
        type = types.str;
        default = "Hyggr/Hyggr";
        description = "The GitHub repository (owner/name) to deploy from.";
      };
      branch = mkOption {
        type = types.str;
        default = "main";
        description = "The branch whose newest green commit is deployed.";
      };
      interval = mkOption {
        type = types.str;
        default = "5min";
        description = "How often to look for a new commit (a systemd time span).";
      };
      tokenFile = mkOption {
        type = types.nullOr types.path;
        default = null;
        description = ''
          File with a GitHub token for a private repository: the bare token, or
          a nix.conf line `access-tokens = github.com=…`. A fine-grained token
          needs read access to the repository's Contents and Actions (CI).
        '';
      };
      profile = mkOption {
        type = types.str;
        default = "/nix/var/nix/profiles/${name}";
        description = ''
          The Nix profile the services run from. `nix-env --list-generations
          --profile <profile>` lists deploys; `--rollback` undoes the last one.
        '';
      };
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
        ExecStart = synapseStart;
        StateDirectory = synapseName;
        RuntimeDirectory = synapseName;
        LoadCredential = [
          "shared-secret:${cfg.sharedSecretFile}"
        ]
        ++ smtpCredentials;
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
      }
      // lib.optionalAttrs (cfg.smtp != null) {
        HYGGR_SMTP_HOST = cfg.smtp.host;
        HYGGR_SMTP_PORT = toString cfg.smtp.port;
        HYGGR_SMTP_FROM = cfg.smtp.from;
      };
      script = ''
        HYGGR_SHARED_SECRET="$(< "$CREDENTIALS_DIRECTORY/shared-secret")"
        export HYGGR_SHARED_SECRET
      ''
      + lib.optionalString (cfg.smtp != null) ''
        HYGGR_SMTP_USER="$(< "$CREDENTIALS_DIRECTORY/smtp-user")"
        HYGGR_SMTP_PASSWORD="$(< "$CREDENTIALS_DIRECTORY/smtp-password")"
        export HYGGR_SMTP_USER HYGGR_SMTP_PASSWORD
      ''
      + ''
        exec ${app}/bin/hyggr
      '';
      serviceConfig = serviceDefaults // {
        LoadCredential = [
          "shared-secret:${cfg.sharedSecretFile}"
        ]
        ++ smtpCredentials;
      };
    };

    services.caddy = mkIf cfg.configureCaddy {
      enable = true;
      virtualHosts.${cfg.domain}.extraConfig = site;
    };

    # --- autoDeploy ------------------------------------------------------------

    # On the first start the profile is the package; deploys move it on from there.
    systemd.services."${name}-profile" = mkIf dcfg.enable {
      description = "The profile ${name} runs from";
      requiredBy = [
        "${synapseName}.service"
        "${name}.service"
      ];
      before = [
        "${synapseName}.service"
        "${name}.service"
      ];
      serviceConfig = {
        Type = "oneshot";
        RemainAfterExit = true;
      };
      script = ''
        [ -e ${dcfg.profile} ] || ${config.nix.package}/bin/nix-env --profile ${dcfg.profile} --set ${cfg.package}
      '';
    };

    systemd.services."${name}-deploy" = mkIf dcfg.enable {
      description = "Deploy ${name} from ${dcfg.repository}";
      after = [
        "network-online.target"
        "${name}-profile.service"
      ];
      wants = [ "network-online.target" ];
      environment = {
        REPO = dcfg.repository;
        BRANCH = dcfg.branch;
        PROFILE = dcfg.profile;
        SERVER_UNIT = "${name}.service";
        SYNAPSE_UNIT = "${synapseName}.service";
        SERVER_URL = "http://127.0.0.1:${toString cfg.port}";
        SYNAPSE_URL = "http://127.0.0.1:${toString cfg.synapsePort}";
        HOME = "/var/lib/${name}-deploy";
      };
      serviceConfig = {
        Type = "oneshot";
        ExecStart = lib.getExe deploy;
        StateDirectory = "${name}-deploy";
        LoadCredential = lib.optional (dcfg.tokenFile != null) "token:${dcfg.tokenFile}";
      };
    };

    systemd.timers."${name}-deploy" = mkIf dcfg.enable {
      wantedBy = [ "timers.target" ];
      timerConfig = {
        OnBootSec = "2min";
        OnUnitActiveSec = dcfg.interval;
      };
    };
  };
}
