#!/bin/sh
# Install AgentProof latest release, verified against SHA256SUMS.txt
set -eu
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m); case "$ARCH" in x86_64) ARCH=amd64;; aarch64|arm64) ARCH=arm64;; esac
BASE="https://github.com/segfaultshade/agentproof/releases/latest/download"
BIN="agentproof-${OS}-${ARCH}"
curl -fsSLO "$BASE/$BIN"
curl -fsSLO "$BASE/SHA256SUMS.txt"
grep " $BIN\$" SHA256SUMS.txt | sha256sum -c -
chmod +x "$BIN"
mv "$BIN" agentproof
./agentproof --version
