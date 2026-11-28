# OCI image

The image is intentionally a user-space/container shell. It must never be
described as access to the host shell. The container build requires a binary
for the target architecture and a separate runtime test; credentials are
provided at runtime and are not copied into the image.
