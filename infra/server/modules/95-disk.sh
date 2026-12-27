# shellcheck shell=bash
# Disk insurance (EM 27.12: the disk filled with old images and staging could not
# start postgres): goyce-disk-check daily — old portal images and releases beyond
# 3+3 (goyce-image-gc, also run by every deploy), dangling images, `df /` with
# "DISK WARNING" above 80 % (goyce-backup status, journal, failed unit).

install_file "$INFRA_DIR/files/deploy/goyce-disk-check" /usr/local/sbin/goyce-disk-check 755 || true
units_changed=0
for u in goyce-disk-check.service goyce-disk-check.timer; do
  if install_file "$INFRA_DIR/files/systemd/$u" "/etc/systemd/system/$u" 644; then units_changed=1; fi
done
if [[ "$(stat -c '%u %a' /var/lib/goyce-backup 2>/dev/null)" != "0 700" ]]; then
  install -d -m 700 -o 0 -g 0 /var/lib/goyce-backup
  changed /var/lib/goyce-backup
fi
if is_test; then
  log "test: skipped timer"
else
  if [[ $units_changed == 1 ]]; then svc daemon-reload; fi
  ensure_enabled goyce-disk-check.timer
fi
# Explicit status: a false test as the last line would end bootstrap (#196).
true
