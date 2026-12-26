{
  description = "Tools of this project: `nix develop -c <tool>`";
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.11";
  outputs =
    { nixpkgs, ... }:
    let
      pkgs = nixpkgs.legacyPackages.x86_64-linux;
    in
    {
      devShells.x86_64-linux.default = pkgs.mkShellNoCC {
        packages = with pkgs; [
          go
          golangci-lint
          reuse
          treefmt
          prettier
          djlint
          shfmt
          nixfmt
          shellcheck
          yamllint
          markdownlint-cli2
          lychee
          hadolint
          actionlint
          zizmor
          deadnix
        ];
      };
    };
}
