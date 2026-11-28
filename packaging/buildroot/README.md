# Buildroot

The package is a Buildroot definition, not a generic Linux package renamed
for embedded systems. Add the `Config.in` and `.mk` files to a Buildroot
external tree, select the exact target libc/architecture, and build with the
matching Go package/toolchain. No service is enabled automatically; systems
without a PTY are a restricted command runner at best.
