
# codev

1. Find servers: `tsh ls --query 'exists(labels.codev)' --format json | jq -r '.[].spec.hostname'`
2. One server: use it. Several: ask the user which one.
3. Run every command there: `tsh ssh root@<server> 'cd /workspace && <cmd>'`
   - Login must be `root` (`beams` is denied).
   - Edit files with remote commands (e.g. `cat > file <<'EOF'`, `sed`, `patch`).
4. Project is in `/workspace`.
5. Install missing tools on the server.
6. Never work locally unless the user asks.
7. Then wait for the user's code and test instructions.
