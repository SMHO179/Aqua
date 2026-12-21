{ self }:
{ config, lib, pkgs, ... }:
let
  cfg = config.programs.aqua;
in
{
  options.programs.aqua = {
    enable = lib.mkEnableOption "Aqua, the themed NixOS package manager frontend";

    package = lib.mkOption {
      type = lib.types.package;
      default = self.packages.${pkgs.system}.default;
      defaultText = lib.literalExpression "aqua.packages.${pkgs.system}.default";
      description = "The Aqua package to add to the system profile.";
    };
  };

  config = lib.mkIf cfg.enable {
    environment.systemPackages = [ cfg.package ];
  };
}
