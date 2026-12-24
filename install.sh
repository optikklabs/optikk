#!/bin/sh
# Optikk CLI installer.
#
#   curl -fsSL https://optikk.in/install.sh | sh
#
# Environment overrides:
#   OPTIKK_VERSION        install a specific version (e.g. "v0.3.1"); default: latest release
#   OPTIKK_INSTALL_DIR    install directory; default: /usr/local/bin
#   OPTIKK_VERIFY_COSIGN  set to "required" to fail if cosign is not installed
set -eu

REPO="optikklabs/optikk"
INSTALL_DIR="${OPTIKK_INSTALL_DIR:-/usr/local/bin}"
VERIFY_COSIGN="${OPTIKK_VERIFY_COSIGN:-auto}"
OIDC_ISSUER="https://token.actions.githubusercontent.com"
IDENTITY_RE='^https://github\.com/optikklabs/optikk/\.github/workflows/release\.yml@refs/tags/v[0-9]'

fail() {
  echo "error: $1" >&2
  echo "Manual downloads: https://github.com/${REPO}/releases" >&2
  exit 1
}

command -v curl >/dev/null 2>&1 || fail "curl is required"
command -v tar >/dev/null 2>&1 || fail "tar is required"

case "$(uname -s)" in
  Darwin) OS="darwin" ;;
  Linux) OS="linux" ;;
  *) fail "unsupported OS: $(uname -s) (darwin and linux only)" ;;
esac

case "$(uname -m)" in
  x86_64 | amd64) ARCH="amd64" ;;
  arm64 | aarch64) ARCH="arm64" ;;
  *) fail "unsupported architecture: $(uname -m) (amd64 and arm64 only)" ;;
esac

TAG="${OPTIKK_VERSION:-}"
if [ -z "$TAG" ]; then
  TAG=$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" |
    grep '"tag_name"' | head -n 1 | sed -E 's/.*"tag_name": *"([^"]+)".*/\1/')
  [ -n "$TAG" ] || fail "could not resolve the latest release tag"
fi
VERSION="${TAG#v}"

ARCHIVE="optikk_${VERSION}_${OS}_${ARCH}.tar.gz"
CHECKSUMS="optikk_${VERSION}_checksums.txt"
BUNDLE="${CHECKSUMS}.sigstore.json"
BASE_URL="https://github.com/${REPO}/releases/download/${TAG}"

TMP_DIR=$(mktemp -d)
trap 'rm -rf "$TMP_DIR"' EXIT

echo "Downloading optikk ${TAG} (${OS}/${ARCH})..."
curl -fsSL -o "${TMP_DIR}/${ARCHIVE}" "${BASE_URL}/${ARCHIVE}" ||
  fail "download failed: ${BASE_URL}/${ARCHIVE}"
curl -fsSL -o "${TMP_DIR}/${CHECKSUMS}" "${BASE_URL}/${CHECKSUMS}" ||
  fail "download failed: ${BASE_URL}/${CHECKSUMS}"

# Verify Cosign keyless signature bundle when cosign is installed (fail closed).
if command -v cosign >/dev/null 2>&1; then
  curl -fsSL -o "${TMP_DIR}/${BUNDLE}" "${BASE_URL}/${BUNDLE}" ||
    fail "signature bundle download failed: ${BASE_URL}/${BUNDLE}"
  cosign verify-blob \
    --bundle "${TMP_DIR}/${BUNDLE}" \
    --certificate-oidc-issuer "${OIDC_ISSUER}" \
    --certificate-identity-regexp "${IDENTITY_RE}" \
    "${TMP_DIR}/${CHECKSUMS}" >/dev/null ||
    fail "cosign signature verification failed for ${CHECKSUMS}"
elif [ "$VERIFY_COSIGN" = "required" ]; then
  fail "OPTIKK_VERIFY_COSIGN=required, but cosign is not installed"
else
  echo "warning: cosign not installed; skipping signature verification (SHA-256 check still enforced)" >&2
fi

if command -v sha256sum >/dev/null 2>&1; then
  SHA_CMD="sha256sum"
elif command -v shasum >/dev/null 2>&1; then
  SHA_CMD="shasum -a 256"
else
  fail "sha256sum or shasum is required to verify the download"
fi
(cd "$TMP_DIR" && grep " ${ARCHIVE}\$" "$CHECKSUMS" | $SHA_CMD -c - >/dev/null) ||
  fail "checksum verification failed for ${ARCHIVE}"

tar -xzf "${TMP_DIR}/${ARCHIVE}" -C "$TMP_DIR" optikk

if [ -w "$INSTALL_DIR" ]; then
  install -m 755 "${TMP_DIR}/optikk" "${INSTALL_DIR}/optikk"
else
  echo "Escalating to sudo to write to ${INSTALL_DIR}..."
  sudo install -m 755 "${TMP_DIR}/optikk" "${INSTALL_DIR}/optikk"
fi

echo "Installed optikk ${TAG} to ${INSTALL_DIR}/optikk"
"${INSTALL_DIR}/optikk" version
case ":${PATH}:" in
  *":${INSTALL_DIR}:"*) ;;
  *) echo "note: ${INSTALL_DIR} is not on your PATH" ;;
esac
