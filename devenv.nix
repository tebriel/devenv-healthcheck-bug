{ pkgs, lib, config, inputs, ... }:
let
  port = 8080;
in {
  env = {
    PORT = toString port;
  };

  languages = {
    go.enable = true;
  };

  processes = {
    web = {
      exec = "go run main.go";
      watch = {
        paths = [ ./. ];
        extensions = [ ".go" ];
      };
      ready = {
        http.get = {
          inherit port;
          path = "/ready";
        };
      };
    };
  };
}
