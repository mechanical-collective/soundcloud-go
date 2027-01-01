{
  description = "soundcloud-go development environment";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};

        # Everything `task check` needs. CI runs in this shell too, so the
        # versions here ARE the versions CI uses: bump them by updating
        # flake.lock, never by pinning a tool inside a workflow.
        ciPackages = with pkgs; [
          go
          golangci-lint
          go-task
          nodejs # npm comes with it; the docs site is npm-managed
        ];

        # Editor and debug tooling: local only, irrelevant to CI.
        devPackages = with pkgs; [
          delve
          gopls
          gotools
        ];
      in
      {
        devShells = {
          default = pkgs.mkShell {
            packages = ciPackages ++ devPackages;
          };

          # Lean shell used by .github/workflows/*.yml.
          ci = pkgs.mkShell {
            packages = ciPackages;
          };
        };
      }
    );
}
