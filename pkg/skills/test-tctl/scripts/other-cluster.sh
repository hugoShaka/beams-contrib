#!/bin/bash

set -euo pipefail
unset TELEPORT_LOGIN_AGENT_DIR
unset TELEPORT_PROXY
unset TELEPORT_CLUSTER
unset TELEPORT_AUTH_SERVER
export TELEPORT_TOOLS_VERSION="off"
export TELEPORT_HOME="$HOME/.tsh-other"
exec "$@"
