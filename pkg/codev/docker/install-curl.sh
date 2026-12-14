#!/bin/sh
# Install curl with the first package manager found. Run at image build.
set -e
command -v curl >/dev/null && exit 0
if command -v apt-get >/dev/null; then
	apt-get update && apt-get install -y --no-install-recommends curl ca-certificates && rm -rf /var/lib/apt/lists/*
elif command -v apk >/dev/null; then
	apk add --no-cache curl ca-certificates
elif command -v dnf >/dev/null; then
	dnf install -y curl ca-certificates && dnf clean all
elif command -v microdnf >/dev/null; then
	microdnf install -y curl ca-certificates && microdnf clean all
elif command -v yum >/dev/null; then
	yum install -y curl ca-certificates && yum clean all
elif command -v zypper >/dev/null; then
	zypper --non-interactive install curl ca-certificates && zypper clean --all
elif command -v pacman >/dev/null; then
	pacman -Sy --noconfirm curl ca-certificates && pacman -Scc --noconfirm
else
	echo "install-curl: no supported package manager found" >&2
	exit 1
fi
