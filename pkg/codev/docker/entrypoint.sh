#!/bin/sh
# Persist container env for Teleport SSH sessions (root). Run at container start.
set -e
mkdir -p /root/.tsh
env | grep -vE '^(PATH|HOME|USER|LOGNAME|SHELL|HOSTNAME|PWD|SHLVL|TERM|_)=' > /root/.tsh/environment
chmod 600 /root/.tsh/environment
# PATH for non-interactive sessions: Teleport takes default PATH from login.defs
sed -i '/^ENV_SUPATH/d' /etc/login.defs 2>/dev/null || true
echo "ENV_SUPATH PATH=$PATH" >> /etc/login.defs
# PATH for login shells: /etc/profile resets it
sed -i '/# container-env$/d' /etc/profile
echo "export PATH='$PATH' # container-env" >> /etc/profile
exec "$@"
