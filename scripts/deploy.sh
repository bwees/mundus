#!/usr/bin/env bash
# Pushes dist/mundus and dist/web to the device and restarts mundus.
#
# The device's init script keeps mundus running in a restart loop, so this
# only swaps the files and kills the running process; the loop starts the new
# binary. Starting another copy here would leave two fighting over the ports.
set -euo pipefail

: "${DEVICE:?set DEVICE, e.g. wlab@192.168.30.93}"
: "${DEVICE_DIR:?set DEVICE_DIR}"

ssh "$DEVICE" "sudo mkdir -p '$DEVICE_DIR' && sudo chown -R wlab '$DEVICE_DIR'"
# Staged then renamed: Linux refuses to open a running executable for writing.
ssh "$DEVICE" "cat > '$DEVICE_DIR/mundus.new' && chmod +x '$DEVICE_DIR/mundus.new'" < dist/mundus
tar --no-xattrs -C dist/web -czf - . | ssh "$DEVICE" "rm -rf '$DEVICE_DIR/web.new' && mkdir -p '$DEVICE_DIR/web.new' && tar -C '$DEVICE_DIR/web.new' -xzf -"

ssh "$DEVICE" sh -s -- "$DEVICE_DIR" <<'REMOTE'
set -eu
D=$1
RESTART_WAIT_SECONDS=20

# The device has no pgrep; match the binary itself, not the loop's `sh -c`.
mundus_pid() { ps | awk -v exe="$D/mundus" '$3 == exe && $4 == "-config" { print $1 }'; }

old=$(mundus_pid)
# mundus is a symlink into the updater's A/B slots once a release has been
# applied; replace the slot it points at so the symlink stays intact.
target=$(readlink -f "$D/mundus" 2>/dev/null || echo "$D/mundus")
mv "$D/mundus.new" "$target"
# A leftover marker would make the loop roll back to the previous slot.
rm -f "$D/mundus.update-pending"

rm -rf "$D/web.old"
[ -d "$D/web" ] && mv "$D/web" "$D/web.old"
mv "$D/web.new" "$D/web"

[ -n "$old" ] && kill "$old"
for _ in $(seq "$RESTART_WAIT_SECONDS"); do
  sleep 1
  new=$(mundus_pid)
  if [ -n "$new" ] && [ "$new" != "$old" ]; then
    echo "deployed (pid $new)"
    exit 0
  fi
done
echo "FAILED: mundus did not restart"
tail -20 "$D/mundus.log"
exit 1
REMOTE
