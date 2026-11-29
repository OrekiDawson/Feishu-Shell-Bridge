# Termux / Android experimental target

Termux is Android plus its own userland, ABI and package prefix. Its package
must not reuse the Debian/Ubuntu package. The Termux package definition below
installs under `$PREFIX` and is intended for the official `termux-packages`
build environment.

The ARM64 artifact is only considered a Termux build after it is built with
the Android-aware Go/NDK toolchain and inspected on-device. Without an Android
toolchain or a real device, status remains `RUNTIME_UNTESTED`.

The service examples use `termux-services` and the optional `Termux:Boot`
hook. Android battery management may stop background processes; the tool does
not request root or disable Android security controls.

## Explicit experimental installation

There is no verified stable Termux artifact. The installer requires an explicit
version, for example `VERSION=0.1.0-experimental.1 bash install.sh`.
This archive is EXPERIMENTAL / UNTESTED / UNSIGNED. SHA-256 verification does
not establish a signature or device compatibility. The installer supports both
versioned and historical archive names and requires the matching checksum.
