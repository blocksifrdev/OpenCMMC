"""Canonical names for the four supported OpenCMMC release archives."""

PLATFORMS = (
    ("windows", "amd64"),
    ("windows", "arm64"),
    ("linux", "amd64"),
    ("linux", "arm64"),
)
ARCHIVE_SUFFIXES = (".zip", ".tar.gz")
CHECKSUM_METADATA = {
    "SBOM.spdx.json",
    "opencmmc-provenance.sigstore.json",
    "opencmmc-sbom.sigstore.json",
}


def archive_name(version: str, system: str, arch: str) -> str:
    extension = ".zip" if system == "windows" else ".tar.gz"
    return f"opencmmc-{version}-{system}-{arch}{extension}"


def archive_names(version: str) -> tuple[str, ...]:
    return tuple(archive_name(version, system, arch) for system, arch in PLATFORMS)
