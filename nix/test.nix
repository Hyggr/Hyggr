# Two VMs with the module (services.hyggr):
#   machine    Caddy serving its site: an account, an event and the web app work
#              through Caddy. Also fails when the Go server needs a setting the
#              module doesn't give it. Synapse and the Go server get the SMTP settings.
#   deploying  with autoDeploy: the services run from the profile, and the deploy
#              script decides right on a fake GitHub API (there's no network).
self:
{ pkgs, lib, ... }:
let
  hyggr = {
    enable = true;
    domain = "hyggr.test";
    sharedSecretFile = pkgs.writeText "shared-secret" "test-secret";
    configureCaddy = false;
  };

  # Answers the deploy script's GitHub API calls from /tmp/github.json, a map from
  # path to the JSON to return. Of the query, only head_sha counts.
  fakeGithub = pkgs.writers.writePython3 "fake-github" { } ''
    import http.server
    import json
    from urllib.parse import parse_qs, urlsplit


    class Handler(http.server.BaseHTTPRequestHandler):
        def do_GET(self):
            url = urlsplit(self.path)
            sha = parse_qs(url.query).get("head_sha", [""])[0]
            key = url.path + (f"?head_sha={sha}" if sha else "")
            with open("/tmp/github.json") as f:
                body = json.load(f).get(key)
            self.send_response(200 if body is not None else 404)
            self.end_headers()
            self.wfile.write(json.dumps(body).encode())


    http.server.HTTPServer(("127.0.0.1", 9000), Handler).serve_forever()
  '';
in
{
  name = "hyggr";

  nodes.machine =
    { config, ... }:
    {
      imports = [ self.nixosModules.default ];
      virtualisation.memorySize = 2048;
      services.hyggr = hyggr // {
        smtp = {
          host = "smtp.test";
          from = "hyggr@hyggr.test";
          userFile = pkgs.writeText "smtp-user" "mailer\n";
          passwordFile = pkgs.writeText "smtp-password" "p'ss\"word\n";
        };
      };
      # Plain HTTP on localhost, with the module's site.
      services.caddy = {
        enable = true;
        virtualHosts."http://localhost".extraConfig = config.services.hyggr.caddySite;
      };
      environment.systemPackages = [ pkgs.curl ];
    };

  nodes.deploying = {
    imports = [ self.nixosModules.default ];
    virtualisation.memorySize = 2048;
    services.hyggr = hyggr // {
      autoDeploy.enable = true;
    };
    # The test runs deploys itself, against the fake API.
    systemd.timers.hyggr-deploy.wantedBy = lib.mkForce [ ];
    systemd.services.hyggr-deploy.environment.GITHUB_API = "http://127.0.0.1:9000";
    systemd.services.fake-github = {
      wantedBy = [ "multi-user.target" ];
      serviceConfig.ExecStart = fakeGithub;
    };
    environment.systemPackages = [ pkgs.curl ];
  };

  testScript = ''
    import json

    start_all()
    machine.wait_for_open_port(3000, timeout=120)
    machine.wait_for_unit("caddy.service")

    def call(method, path, body=None, token=None):
        args = f"-sf -X {method} -H 'Content-Type: application/json'"
        if token:
            args += f" -H 'Authorization: Bearer {token}'"
        if body is not None:
            args += f" -d '{json.dumps(body)}'"
        return json.loads(machine.succeed(f"curl {args} http://localhost{path}"))

    with subtest("Synapse answers through Caddy"):
        call("GET", "/_matrix/client/versions")

    with subtest("Synapse has the SMTP settings, without the files' newlines"):
        email = json.loads(machine.succeed("cat /run/hyggr-synapse/email.json"))["email"]
        assert email["smtp_user"] == "mailer", email
        assert email["smtp_pass"] == "p'ss\"word", email
        assert email["notif_from"] == "%(app)s <hyggr@hyggr.test>", email
        machine.succeed("[ $(stat -c %a /run/hyggr-synapse/email.json) = 600 ]")

    with subtest("the Go server sends emails about changes to events"):
        machine.fail("journalctl -u hyggr -o cat | grep -q 'HYGGR_SMTP_HOST is not set'")

    with subtest("an account and an event"):
        session = call("POST", "/api/users", {"username": "anna", "password": "password1"})
        assert session["userId"] == "@anna:hyggr.test", session
        event = call("POST", "/api/events", {"title": "Movie night"}, token=session["accessToken"])
        assert event["roomId"].startswith("!"), event

    with subtest("the web app"):
        machine.succeed("curl -sf http://localhost/ | grep -q '<div'")
        machine.succeed("curl -sf http://localhost/some/route | grep -q '<div'")
        status = machine.succeed("curl -s -o /dev/null -w '%{http_code}' http://localhost/assets/missing.js")
        assert status == "404", status

    with subtest("autoDeploy: the services run from the profile"):
        deploying.wait_for_open_port(3000, timeout=120)
        deploying.succeed("test -e /nix/var/nix/profiles/hyggr/bin/hyggr")
        deploying.succeed("curl -sf http://127.0.0.1:3000/api/health")
        deploying.wait_for_unit("fake-github.service")

    repo = "/repos/Hyggr/Hyggr"
    a, b, c = "a" * 40, "b" * 40, "c" * 40

    def github(routes):
        deploying.succeed(f"cat > /tmp/github.json <<'EOF'\n{json.dumps(routes)}\nEOF")

    def deploy():
        deploying.execute("systemctl start hyggr-deploy.service")
        return deploying.succeed("journalctl -u hyggr-deploy.service -o cat")

    def failed():
        return deploying.execute("cat /var/lib/hyggr-deploy/failed")[1].strip()

    def runs(*conclusions):
        return {"total_count": len(conclusions), "workflow_runs": [
            {"status": "completed" if c else "in_progress", "conclusion": c} for c in conclusions]}

    with subtest("autoDeploy says which GitHub call failed"):
        github({})
        assert "GitHub answered 404 to commits/main" in deploy()

    with subtest("autoDeploy waits while CI runs"):
        github({f"{repo}/commits/main": {"sha": a}, f"{repo}/actions/runs?head_sha={a}": runs("success", None)})
        assert f"{a}: waiting for CI" in deploy()
        assert failed() == ""

    with subtest("autoDeploy skips a commit whose CI failed"):
        github({f"{repo}/commits/main": {"sha": a}, f"{repo}/actions/runs?head_sha={a}": runs("success", "failure")})
        assert f"{a}: CI failed" in deploy()
        assert failed() == a

    with subtest("a hashes-only commit counts as its parent, then gets built"):
        github({
            f"{repo}/commits/main": {"sha": b},
            f"{repo}/actions/runs?head_sha={b}": runs(),
            f"{repo}/commits/{b}": {"files": [{"filename": "nix/hashes.json"}], "parents": [{"sha": c}]},
            f"{repo}/actions/runs?head_sha={c}": runs("success", "skipped"),
        })
        log = deploy()
        assert f"Deploying {b}" in log, log
        # No network here, so the build fails; the services keep running.
        assert failed() == b
        deploying.succeed("curl -sf http://127.0.0.1:3000/api/health")
  '';
}
