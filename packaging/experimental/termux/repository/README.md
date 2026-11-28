# Termux APT repository (experimental)

Termux packages use Debian archive metadata but are built for the Termux
prefix and Android/Bionic ABI. Do not publish the ordinary Linux DEB here.

After building with the official `termux-packages/build-package.sh`, place
the resulting ARM64 `.deb` in an architecture-specific repository directory
and generate `Packages`/`Packages.gz` with `dpkg-scanpackages`. Serve the
directory over HTTPS and add it in Termux with:

```sh
echo 'deb [trusted=yes] https://HOST/termux stable main' > "$PREFIX/etc/apt/sources.list.d/feishu-shell-bridge.list"
pkg update
pkg install feishu-shell-bridge
```

`trusted=yes` is only a local experimental fallback. A real public repository
must sign its Release metadata and distribute its signing key. No repository
or signing key is created by this project automatically.
