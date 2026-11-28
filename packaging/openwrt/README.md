# OpenWrt / ImmortalWrt

The package is an SDK/feed definition, not a Debian package renamed to `.ipk`.
Build it with the matching OpenWrt or ImmortalWrt SDK for the exact
target/subtarget. The same adapter can be copied into an ImmortalWrt feed only
after checking its ABI and libc.

The procd service uses `nobody` and does nothing until an administrator creates
the configuration. A restricted target without a usable PTY must be reported
as limited; it must not be presented as a full desktop terminal.

`PKG_SOURCE_VERSION` and `PKG_MIRROR_HASH` intentionally contain placeholders
until a release commit is selected. The package must not be built from an
unverified moving branch.
