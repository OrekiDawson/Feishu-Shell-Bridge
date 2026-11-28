# Synology DSM SPK definition

Synology SPKs are model/DSM specific. The official Toolkit uses
`SynoBuildConf/depends`, `build`, and `install`, then packs the result with
`PkgCreate.py`; a generic SPK is intentionally not generated here. See the
official [Toolkit guide](https://help.synology.com/developer-guide/toolkit/toolkit.html).

Before a real package is built, select the DSM version and CPU family, use the
matching SDK, add the binary built for that ABI, and run install/upgrade/
uninstall tests on that DSM model. The service must remain a user-scoped or
explicitly restricted process and must not expose the NAS management plane.
