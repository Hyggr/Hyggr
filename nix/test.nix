# A VM with the module (services.hyggr) and Caddy serving its site: an account,
# an event and the web app work through Caddy. Also fails when the Go server
# needs a setting the module doesn't give it.
# Run: nix build .#checks.x86_64-linux.vm
self:
{ pkgs, ... }:
{
  name = "hyggr";

  nodes.machine =
    { config, ... }:
    {
      imports = [ self.nixosModules.default ];
      virtualisation.memorySize = 2048;

      services.hyggr = {
        enable = true;
        domain = "hyggr.test";
        sharedSecretFile = pkgs.writeText "shared-secret" "test-secret";
        configureCaddy = false;
      };
      # Plain HTTP on localhost, with the module's site.
      services.caddy = {
        enable = true;
        virtualHosts."http://localhost".extraConfig = config.services.hyggr.caddySite;
      };
      environment.systemPackages = [
        pkgs.curl
        pkgs.jq
      ];
    };

  testScript = ''
    import json

    machine.wait_for_unit("hyggr.service")
    machine.wait_until_succeeds("journalctl -u hyggr.service | grep -q 'hyggr listening'", timeout=120)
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
  '';
}
