#!/usr/bin/env bash
# Executed inside the throw-away Rocky Linux 10 container by container-test.sh.
# Never run this on a real server. Rocky Linux 10.
set -euo pipefail
B=/opt/goyce/infra/server/bootstrap.sh
FAILED=0
pass() { printf '  PASS  %s\n' "$1"; }
fail() { printf '  FAIL  %s\n' "$1"; FAILED=1; }
ok()      { local d=$1; shift; if "$@" >/dev/null 2>&1; then pass "$d"; else fail "$d"; fi; }
refused() { local d=$1; shift; if "$@" >/dev/null 2>&1; then fail "$d"; else pass "$d"; fi; }
in_groups() { grep -qx -- "$2" <<<"$(id -nG "$1" | tr ' ' '\n')"; }
changed0()  { grep -q 'done: changed=0$' "$1"; }

echo "== setup: fake VPS (root key as set at Hetzner)"
if [[ -f /tmp/extra-ca.crt ]]; then   # test-environment TLS proxy only
  cp /tmp/extra-ca.crt /etc/pki/ca-trust/source/anchors/test-proxy.crt
  update-ca-trust
fi
dnf -y -q install openssh-clients iproute procps-ng >/dev/null
install -d -m 700 /root/.ssh
ssh-keygen -q -t ed25519 -N '' -f /tmp/admin_key -C test-admin
cp /tmp/admin_key.pub /root/.ssh/authorized_keys

echo "== run 1"
if $B > /tmp/run1.log 2>&1; then pass "run 1: $(tail -1 /tmp/run1.log)"; else cat /tmp/run1.log; fail "run 1"; exit 1; fi

echo "== run 2 (idempotency)"
$B > /tmp/run2.log 2>&1 || { cat /tmp/run2.log; fail "run 2"; exit 1; }
if changed0 /tmp/run2.log; then pass "run 2: changed=0"; else grep changed /tmp/run2.log; fail "run 2 changed something"; fi

echo "== SSH"
/usr/sbin/sshd -E /tmp/sshd.log
sleep 1
O=(-n -o BatchMode=yes -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o ConnectTimeout=5 -o LogLevel=ERROR)
ok      "admin key login + sudo"        ssh "${O[@]}" -i /tmp/admin_key ganjali@127.0.0.1 'sudo -n true'
refused "root login refused"            ssh "${O[@]}" -i /tmp/admin_key root@127.0.0.1 true
refused "deploy without its key refused" ssh "${O[@]}" -i /tmp/admin_key deploy@127.0.0.1 true
refused "password auth refused"         ssh "${O[@]}" -o PubkeyAuthentication=no \
          -o PreferredAuthentications=password,keyboard-interactive ganjali@127.0.0.1 true
refused "deploy has no sudo (wheel)"    in_groups deploy wheel
ok      "deploy in docker group"        in_groups deploy docker
ok      "sudoers mode 440"              test "$(stat -c '%a' /etc/sudoers.d/90-goyce-admin)" = 440
ok      "admin in wheel"                in_groups ganjali wheel
ok      "authorized_keys mode 600"      test "$(stat -c '%a' /home/ganjali/.ssh/authorized_keys)" = 600

echo "== ssh-audit"
ssh-audit -n 127.0.0.1 > /tmp/audit.txt 2>&1 || true
refused "ssh-audit: no [fail]"          grep -q '\[fail\]' /tmp/audit.txt
echo "  info  ssh-audit warnings: $(grep -c '\[warn\]' /tmp/audit.txt || true)"

echo "== fail2ban"
ok "fail2ban config test"               fail2ban-client -t

echo "== firewalld (permanent config)"
FW=firewall-offline-cmd
ok      "default zone public"           test "$($FW --get-default-zone)" = public
ok      "public: only ssh (SSH_PUBLIC=1)" test "$($FW --zone=public --list-services)" = ssh
ok      "public: no ports"              test -z "$($FW --zone=public --list-ports)"
ok      "trusted: tailscale0"           grep -qw tailscale0 <<<"$($FW --zone=trusted --list-interfaces)"
SSH_PUBLIC=0 $B 60-firewall > /tmp/run3.log 2>&1 || { cat /tmp/run3.log; fail "SSH_PUBLIC=0 run"; }
ok      "SSH_PUBLIC=0: public has no services" test -z "$($FW --zone=public --list-services)"
$B > /tmp/run4.log 2>&1
$B > /tmp/run5.log 2>&1
ok "back to SSH_PUBLIC=1, rerun changed=0" changed0 /tmp/run5.log

echo "== repos and services"
ok "docker repo key pinned (file://)"   grep -q 'gpgkey=file:///etc/pki/rpm-gpg/goyce-docker.gpg' /etc/yum.repos.d/docker-ce.repo
ok "daemon.json selinux-enabled"        grep -q '"selinux-enabled": true' /etc/docker/daemon.json
ok "dnf-automatic security only"        grep -q '^upgrade_type = security' /etc/dnf/automatic.conf
ok "cloudflared config installed"       grep -q 'http://127.0.0.1:8080' /etc/cloudflared/config.yml
ok "cloudflared unit non-root"          grep -q '^User=cloudflared' /etc/systemd/system/goyce-cloudflared.service

echo "== deploy plumbing (80-deploy)"
ok "deploy scripts installed"           test -x /usr/local/sbin/goyce-deploy -a -x /usr/local/sbin/goyce-deploy-gate
ok "deploy keys file has no keys yet"   test "$(grep -vc '^#' /home/deploy/.ssh/authorized_keys)" = 0
ssh-keygen -q -t ed25519 -N '' -f /tmp/ci-staging
mkdir -p /etc/goyce && cp /tmp/ci-staging.pub /etc/goyce/deploy-ci-staging.pub
$B 80-deploy > /tmp/run6.log 2>&1 || { cat /tmp/run6.log; fail "80-deploy with key"; }
ok "staging key bound to the gate"      grep -q '^restrict,command="/usr/local/sbin/goyce-deploy-gate staging" ssh-ed25519 ' /home/deploy/.ssh/authorized_keys
# sshd 9.9 PerSourcePenalties blocks 127.0.0.1 after the refused logins above: restart it.
pkill -x sshd || true; sleep 1; /usr/sbin/sshd -E /tmp/sshd.log
out=$(ssh -n -i /tmp/ci-staging -o BatchMode=yes -o StrictHostKeyChecking=no deploy@127.0.0.1 'bash -c id' 2>&1 || true)
ok "gate refuses a shell command"       grep -q "only 'deploy" <<<"$out"
out=$(ssh -n -i /tmp/ci-staging -o BatchMode=yes -o StrictHostKeyChecking=no deploy@127.0.0.1 'deploy nothex a b' 2>&1 || true)
ok "gate passes deploy, script validates" grep -q "git sha must be 40 hex" <<<"$out"

key=0x4AAAAAAA_test-Key
out=$(ssh -n -i /tmp/ci-staging -o BatchMode=yes -o StrictHostKeyChecking=no deploy@127.0.0.1 "deploy nothex a b $key" 2>&1 || true)
ok "gate passes the site key on"        grep -q "git sha must be 40 hex" <<<"$out"
out=$(ssh -n -i /tmp/ci-staging -o BatchMode=yes -o StrictHostKeyChecking=no deploy@127.0.0.1 "deploy nothex a b $key more" 2>&1 || true)
ok "gate refuses a sixth word"          grep -q "^gate: usage: deploy" <<<"$out"

echo "== ClamAV helper (85-clamav)"
ok "scan dirs for the worker (65532, 770)" test "$(stat -c '%u %a' /srv/goyce-scan/staging/in)" = "65532 770"
ok "helper and units installed"         test -x /usr/local/sbin/goyce-clamscan -a -f /etc/systemd/system/goyce-clamscan@.path -a -f /etc/systemd/system/goyce-freshclam.timer
ok "pinned ClamAV image"                grep -q '^CLAMAV_IMAGE=clamav/clamav-debian:.*@sha256:' /etc/goyce/clamav.env

echo "== backups (90-backup)"
ok "backup tools installed"             test -x /usr/local/sbin/goyce-db-backup -a -x /usr/local/sbin/goyce-backup -a -x /usr/local/sbin/goyce-promote-content
ok "backup dirs root-only"              test "$(stat -c '%u %a' /var/backups/goyce)" = "0 700"
ok "backup.env 600 root"                test "$(stat -c '%u %a' /etc/goyce/backup.env)" = "0 600"
ok "backup timers installed"            test -f /etc/systemd/system/goyce-backup.timer -a -f /etc/systemd/system/goyce-backup-verify.timer
ok "promote refuses without prod"       bash -c '/usr/local/sbin/goyce-promote-content --dry-run 2>&1 | grep -q "is not running"'
out=$(printf 'x\n' | /usr/local/sbin/goyce-set-secret backup OFFSITE_BUCKET)
ok "set-secret knows the backup file"   grep -q '^OFFSITE_BUCKET=x$' /etc/goyce/backup.env

echo "== disk: image cleanup, deploy refusal, daily check (goyce-image-gc, 95-disk)"
FAKES=/opt/goyce/infra/server/test/fakes
G=/tmp/gc; rm -rf $G; mkdir -p $G/fd $G/deploy/{prod,staging,releases}
: > $G/fd/images; : > $G/fd/containers
dg() { printf 'sha256:%064x' "$1"; }
i=0
for env in prod staging; do
  for n in 1 2 3 4 5 6; do
    i=$((i + 1)); sha=$(printf '%040x' $i)
    printf 'API_IMAGE=ghcr.io/ganjali717/goyche-ashig-api@%s\nWORKER_IMAGE=ghcr.io/ganjali717/goyche-ashig-worker@%s\n' "$(dg $((i*2)))" "$(dg $((i*2+1)))" > "$G/deploy/$env/images.$sha.env"
    touch -d "2026-12-0$n" "$G/deploy/$env/images.$sha.env"
    mkdir -p "$G/deploy/releases/$sha"
    echo "ghcr.io/ganjali717/goyche-ashig-api|<none>|$(dg $((i*2)))|id-a$i" >> $G/fd/images
    echo "ghcr.io/ganjali717/goyche-ashig-worker|<none>|$(dg $((i*2+1)))|id-w$i" >> $G/fd/images
  done
  printf 'sha=%s\n' "$sha" > $G/deploy/$env/current
done
{ echo "ghcr.io/ganjali717/aze-saz-api|<none>|$(dg 900)|id-old"
  echo "ghcr.io/ganjali717/goyche-ashig-api|<none>|$(dg 901)|id-used"
  echo "postgres|<none>|$(dg 902)|id-pg"
  echo "caddy|2|$(dg 903)|id-caddy"
  echo "<none>|<none>|<none>|id-dangling"; } >> $G/fd/images
echo "c1 id-used" > $G/fd/containers
# An old release (not among the newest 3) whose Caddyfile a container mounts.
r2=$(printf '%040x' 2)
echo "edge-caddy $G/deploy/releases/$r2/infra/caddy/Caddyfile" > $G/fd/mounts
mkdir -p "$G/deploy/releases/$r2/infra/caddy" && touch "$G/deploy/releases/$r2/infra/caddy/Caddyfile"
echo "edge-caddy id-pg" >> $G/fd/containers
# An old release with a root-owned leftover (Docker made a dir for a missing bind source).
r1=$(printf '%040x' 1)
mkdir -p "$G/deploy/releases/$r1/infra/caddy/Caddyfile"
chown -R deploy:deploy $G; chown -R root:root "$G/deploy/releases/$r1/infra/caddy/Caddyfile"
(cd /root && runuser -u deploy -- env PATH="$FAKES:$PATH" FAKE_DOCKER=$G/fd GOYCE_DEPLOY_BASE=$G/deploy /usr/local/sbin/goyce-image-gc) > /tmp/gc.log 2>&1 || { cat /tmp/gc.log; fail "goyce-image-gc as deploy"; }
ok "gc as deploy exits 0 with a root leftover" grep -q "skipped 1 (owned by root)" /tmp/gc.log
ok "root leftover skipped, not half-removed" test -d "$G/deploy/releases/$r1/infra/caddy/Caddyfile"
ok "no find noise from the caller's cwd"  bash -c "! grep -q 'Failed to restore initial working directory' /tmp/gc.log"
ok "mounted release dir kept"           test -f "$G/deploy/releases/$r2/infra/caddy/Caddyfile"
ok "mount shown in the summary"         grep -q "skipped 1 (mounted)" /tmp/gc.log
PATH=$FAKES:$PATH FAKE_DOCKER=$G/fd GOYCE_DEPLOY_BASE=$G/deploy /usr/local/sbin/goyce-image-gc > /tmp/gc2.log 2>&1 || { cat /tmp/gc2.log; fail "goyce-image-gc as root"; }
ok "root run removes the leftover"      test ! -e "$G/deploy/releases/$r1"
rm -f $G/fd/mounts
ok "3+3 release files remain"           test "$(find $G/deploy/prod $G/deploy/staging -name 'images.*.env' | wc -l)" = 6
ok "3+3 release dirs remain (+1 mounted)" test "$(find $G/deploy/releases -mindepth 1 -maxdepth 1 | wc -l)" = 7
r12=$(printf '%040x' 12) r4=$(printf '%040x' 4) r3=$(printf '%040x' 3)
ok "newest releases kept"               test -d "$G/deploy/releases/$r12" -a -d "$G/deploy/releases/$r4" -a ! -d "$G/deploy/releases/$r3"
ok "images of 3+3 releases kept"        test "$(grep -c '^ghcr.io/ganjali717/goyche-ashig-' $G/fd/images)" = 13
ok "image used by a container kept"     grep -q '|id-used$' $G/fd/images
ok "old aze-saz image removed"          bash -c "! grep -q '|id-old$' $G/fd/images"
ok "foreign images untouched"           grep -q '|id-pg$' $G/fd/images
ok "caddy untouched"                    grep -q '|id-caddy$' $G/fd/images
ok "dangling image removed"             bash -c "! grep -q '|id-dangling$' $G/fd/images"

FD=$G/fd2; mkdir -p $FD; : > $FD/images; : > $FD/containers
out=$(PATH=$FAKES:$PATH FAKE_DOCKER=$FD FAKE_DF_AVAIL_KB=1048576 GOYCE_REPO_URL=/nonexistent \
      /usr/local/sbin/goyce-deploy staging "$(printf '%040x' 1)" "$(dg 1)" "$(dg 2)" 2>&1 || true)
ok "deploy refused below 3 GB free"     grep -q "disk almost full: 1 GB free, need 3 GB" <<<"$out"
out=$(PATH=$FAKES:$PATH FAKE_DOCKER=$FD FAKE_DF_AVAIL_KB=10485760 GOYCE_REPO_URL=/nonexistent \
      /usr/local/sbin/goyce-deploy staging "$(printf '%040x' 1)" "$(dg 1)" "$(dg 2)" 2>&1 || true)
ok "deploy goes on with enough space"   bash -c "! grep -q 'disk almost full' <<<\"\$1\"" _ "$out"

ok "edge dir for the Caddyfile (deploy, 750)" test "$(stat -c '%U %a' /etc/goyce/edge)" = "deploy 750"
[[ -f /etc/goyce/edge.env ]] || printf 'PROD_HOST=a.test\nSTAGING_HOST=s.a.test\n' > /etc/goyce/edge.env
ok "edge mounts /etc/goyce/edge/Caddyfile" bash -c "GOYCE_REPO_DIR=/opt/goyce /usr/local/sbin/goyce-edge config | grep -q 'source: /etc/goyce/edge/Caddyfile'"
ok "edge never mounts a release dir"    bash -c "! GOYCE_REPO_DIR=/opt/goyce /usr/local/sbin/goyce-edge config | grep -q 'releases/'"
ok "disk check installed"               test -x /usr/local/sbin/goyce-disk-check -a -f /etc/systemd/system/goyce-disk-check.timer
PATH=$FAKES:$PATH FAKE_DOCKER=$FD FAKE_DF_PCT=85 /usr/local/sbin/goyce-disk-check >/dev/null 2>&1 && fail "disk check must fail above 80 %"
ok "DISK WARNING in goyce-backup status" bash -c "/usr/local/sbin/goyce-backup status | grep -q 'disk .*DISK WARNING 85%'"
PATH=$FAKES:$PATH FAKE_DOCKER=$FD FAKE_DF_PCT=23 /usr/local/sbin/goyce-disk-check >/dev/null 2>&1 || fail "disk check at 23 %"
ok "disk OK after cleanup"              bash -c "/usr/local/sbin/goyce-backup status | grep -q 'disk .*OK 23%'"

echo "== versions"
# shellcheck source=/dev/null
. /etc/os-release; echo "  $PRETTY_NAME"
echo "  $(sshd -V 2>&1 | head -1)"
echo "  $(docker --version)"; echo "  $(docker compose version)"
echo "  tailscale $(tailscale version 2>/dev/null | head -1)"
echo "  $(cloudflared --version 2>&1 | head -1)"
echo "  arch $(uname -m)"

if [[ $FAILED == 0 ]]; then echo "ALL CHECKS PASSED"; else echo "SOME CHECKS FAILED"; exit 1; fi
