# shellcheck shell=bash
# Deploy plumbing (I3, PLAN §8.3): deploy scripts, forced-command keys for CI,
# state dirs, docker networks of the edge, server-side secrets (random, never printed).
# CI public keys (Ganjali puts them here; private parts live only in GitHub
# Environment secrets):
#   /etc/goyce/deploy-ci-staging.pub → may only deploy staging
#   /etc/goyce/deploy-ci-prod.pub    → may only deploy prod

ensure_pkgs git openssl

for f in goyce-deploy goyce-deploy-gate goyce-edge goyce-image-gc goyce-secrets-init goyce-set-secret goyce-cf; do
  install_file "$INFRA_DIR/files/deploy/$f" "/usr/local/sbin/$f" 755 || true
done

if [[ "$(stat -c '%a %U' /opt/goyce/deploy 2>/dev/null)" != "750 $DEPLOY_USER" ]]; then
  install -d -m 750 -o "$DEPLOY_USER" -g "$DEPLOY_USER" /opt/goyce/deploy
  changed "/opt/goyce/deploy"
fi

# Caddyfile of the edge in a fixed place (goyce-edge), written by goyce-deploy from
# the deployed release; read by Caddy (uid 65534) through a bind mount, hence 644.
if [[ "$(stat -c '%a %U' /etc/goyce/edge 2>/dev/null)" != "750 $DEPLOY_USER" ]]; then
  install -d -m 750 -o "$DEPLOY_USER" -g "$DEPLOY_USER" /etc/goyce/edge
  changed "/etc/goyce/edge"
fi

# authorized_keys of deploy: one line per environment key, env fixed by the key.
deploy_home=$(getent passwd "$DEPLOY_USER" | cut -d: -f6)
keys=$(mktemp)
echo "# Managed by infra/server/modules/80-deploy.sh — edit /etc/goyce/deploy-ci-<env>.pub instead" > "$keys"
for env in staging prod; do
  pub=/etc/goyce/deploy-ci-$env.pub
  [[ -s "$pub" ]] || continue
  key=$(grep -m1 -E '^ssh-ed25519 [A-Za-z0-9+/=]+' "$pub") || die "$pub: expected one ssh-ed25519 public key"
  printf 'restrict,command="/usr/local/sbin/goyce-deploy-gate %s" %s\n' "$env" "$key" >> "$keys"
done
install_file "$keys" "$deploy_home/.ssh/authorized_keys" 600 "$DEPLOY_USER:$DEPLOY_USER" || true
rm -f "$keys"

if is_test; then
  log "test: skipped docker networks and secrets (need dockerd)"
else
  for net in goyce-edge-prod goyce-edge-staging; do
    if ! docker network inspect "$net" >/dev/null 2>&1; then
      docker network create --driver bridge "$net" >/dev/null
      changed "docker network $net"
    fi
  done
  CADDY_IMAGE=$(sed -n 's/^ *image: \(caddy:.*\)$/\1/p' "$INFRA_DIR/../compose/edge.yml")
  out=$(DEPLOY_USER=$DEPLOY_USER CADDY_IMAGE=$CADDY_IMAGE /usr/local/sbin/goyce-secrets-init) || die "goyce-secrets-init failed"
  while read -r line; do if [[ -n "$line" ]]; then changed "$line"; fi; done <<<"$out"
  # Edge Caddy off release dirs (EM 27.12): once, recreates only Caddy, then checks it.
  if out=$(cd / && runuser -u "$DEPLOY_USER" -- /usr/local/sbin/goyce-edge migrate 2>&1); then
    if ! grep -q "already mounts" <<<"$out"; then changed "edge Caddy now mounts /etc/goyce/edge/Caddyfile"; fi
  else
    printf '%s\n' "$out" >&2; warn "goyce-edge migrate failed — Caddy keeps its old mount; see runbook-i2 §11"
  fi
  # DataGrip roles: apply people-db.env to the running postgres now, not only at
  # the next deploy (idempotent; prints one line per environment).
  for env in staging prod; do
    if [[ -f "/etc/goyce/$env/people-db.env" ]]; then
      (cd / && runuser -u "$DEPLOY_USER" -- /usr/local/sbin/goyce-deploy "$env" sync-role) || warn "role sync for $env failed"
    fi
  done
fi
true   # explicit status: a false test as the last line would end bootstrap (#196)
