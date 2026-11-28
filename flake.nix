{
  description = "Feishu Shell Bridge";
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  outputs = { self, nixpkgs }:
    let systems = [ "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" ];
    in { packages = nixpkgs.lib.genAttrs systems (system:
      let pkgs = import nixpkgs { inherit system; }; in { default = pkgs.buildGoModule {
        pname = "feishu-shell-bridge"; version = "0.1.0"; src = ./.;
        vendorHash = null; nativeBuildInputs = [ pkgs.makeWrapper ];
        postInstall = ''mkdir -p $out/lib/systemd/user; cp packaging/systemd/feishu-shell-bridge-package.service $out/lib/systemd/user/feishu-shell-bridge.service'';
      }; }); };
}
