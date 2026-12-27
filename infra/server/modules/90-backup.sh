# shellcheck shell=bash
# Backups and the staging → prod promotion (EM 27.12, final stage B + C.7):
#   goyce-db-backup <env>     local pg_dump + restore check in a scratch postgres
#   goyce-backup run|verify   daily off-site snapshot (restic) + media originals (rclone copy),
#                             weekly restore check from off-site; timers below
#   goyce-promote-content     staging content → prod, by hand only (runbook-prod-launch.md)
# Off-site credentials: /etc/goyce/backup.env (600 root), set with goyce-set-secret backup KEY.

for f in goyce-db-backup goyce-backup goyce-promote-content; do
  install_file "$INFRA_DIR/files/backup/$f" "/usr/local/sbin/$f" 755 || true
done
for d in /var/backups/goyce /var/lib/goyce-backup /var/cache/goyce-restic; do
  if [[ "$(stat -c '%u %a' "$d" 2>/dev/null)" != "0 700" ]]; then
    install -d -m 700 -o 0 -g 0 "$d"
    changed "$d"
  fi
done
if [[ ! -f /etc/goyce/backup.env ]]; then
  install -m 600 -o root -g root /dev/null /etc/goyce/backup.env
  printf '# Managed by goyce-set-secret backup KEY (see docs/infra/runbook-backup.md)\n' > /etc/goyce/backup.env
  changed /etc/goyce/backup.env
fi
units_changed=0
for u in goyce-backup.service goyce-backup.timer goyce-backup-verify.service goyce-backup-verify.timer; do
  install_file "$INFRA_DIR/files/systemd/$u" "/etc/systemd/system/$u" 644 && units_changed=1
done
if is_test; then
  log "test: skipped timers"
else
  [[ $units_changed == 1 ]] && svc daemon-reload
  ensure_enabled goyce-backup.timer
  ensure_enabled goyce-backup-verify.timer
fi
