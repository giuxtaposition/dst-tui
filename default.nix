{ pkgs, lib }:
pkgs.buildGoModule {
  pname = "dst-tui";
  version = "0.1.0";
  src = ./.;

  vendorHash = lib.fakeHash;

  meta = {
    description = "TUI for managing a Don't Starve Together dedicated server";
    mainProgram = "dst-tui";
    platforms = lib.platforms.linux;
  };
}
