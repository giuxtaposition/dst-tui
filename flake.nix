{
  description = "TUI for Don't Starve Together dedicated server management";

  inputs.nixpkgs.url = "github:nixos/nixpkgs/nixos-25.11";

  outputs = {
    self,
    nixpkgs,
  }: let
    system = "x86_64-linux";
    pkgs = nixpkgs.legacyPackages.${system};

    dst-tui = pkgs.buildGoModule {
      pname = "dst-tui";
      version = "0.1.0";
      src = ./.;
      vendorHash = "sha256-Z3MDMPJ03GRRNX4B2W14jQbdiw+WadbUWNGfvAKlTE0=";
      meta = {
        description = "TUI for managing a Don't Starve Together dedicated server";
        mainProgram = "dst-tui";
        platforms = pkgs.lib.platforms.linux;
      };
    };
  in {
    packages.${system} = {
      inherit dst-tui;
      default = dst-tui;
    };

    nixosModules.default = {pkgs, ...}: {
      environment.systemPackages = [self.packages.${pkgs.stdenv.hostPlatform.system}.dst-tui];
    };

    devShells.${system}.default = pkgs.mkShell {
      packages = with pkgs; [go gopls gotools];
    };
  };
}
