#!/usr/bin/env bash
# Installs or updates VerbrauchsTracker inside a Debian system with systemd.
#
#   container.sh install <release.tar.gz>
#   container.sh update [release.tar.gz]
#
# The Proxmox installer runs this in a fresh container. It also works on any
# other Debian 13 machine.
set -Eeuo pipefail

APP=verbrauchstracker
REPO=derrobin154/VerbrauchsTracker
OPT=/opt/$APP
DATA=/var/lib/$APP
BACKUPS=/var/backups/$APP
ENV_FILE=/etc/$APP.env
KEEP_BACKUPS=5

say() { printf '  %s\n' "$*"; }
fail() {
  printf 'Error: %s\n' "$*" >&2
  exit 1
}

# Not /tmp, which may be mounted without permission to run programs.
WORK=$(mktemp -d -p /var/tmp)
trap 'rm -rf "$WORK"' EXIT

# Unpacks a release into $WORK/release, downloading the latest one if no file
# is given.
fetch() {
  local archive=${1:-}
  if [[ -z $archive ]]; then
    local name base
    name=${APP}_linux_$(dpkg --print-architecture).tar.gz
    base=https://github.com/$REPO/releases/latest/download
    curl -fsSL --retry 3 -o "$WORK/$name" "$base/$name" || fail "The release could not be downloaded."
    curl -fsSL --retry 3 -o "$WORK/SHA256SUMS" "$base/SHA256SUMS" || fail "The checksums could not be downloaded."
    (cd "$WORK" && grep -F " $name" SHA256SUMS | sha256sum --check --status) || fail "The checksum does not match."
    archive=$WORK/$name
  fi
  mkdir -p "$WORK/release"
  tar -xzf "$archive" -C "$WORK/release"
  [[ -x $WORK/release/$APP ]] || fail "The archive does not contain $APP."
}

copy_program() {
  install -d "$OPT"
  install -m 755 "$WORK/release/$APP" "$OPT/$APP.new"
  mv "$OPT/$APP.new" "$OPT/$APP" # atomic, also while the old one is running
  install -m 755 "$WORK/release/container.sh" "$OPT/container.sh"
  install -m 644 "$WORK/release/LICENSE" "$WORK/release/THIRD_PARTY_LICENSES.txt" "$OPT/"
}

healthy() {
  local tries
  for ((tries = 0; tries < 40; tries++)); do
    # shellcheck disable=SC1090
    if (set -a && . "$ENV_FILE" && "$OPT/$APP" healthcheck) 2>/dev/null; then return 0; fi
    sleep 1
  done
  return 1
}

install_app() {
  [[ ! -e $OPT/$APP ]] || fail "$APP is already installed. Run: update"
  export DEBIAN_FRONTEND=noninteractive
  say "Installing PostgreSQL"
  apt-get -qq update
  apt-get -qq -y install --no-install-recommends ca-certificates curl postgresql >/dev/null
  systemctl enable --quiet --now postgresql

  say "Creating the database"
  id "$APP" &>/dev/null || useradd --system --home-dir "$DATA" --shell /usr/sbin/nologin "$APP"
  # The app connects through the local socket as its own system user, so there
  # is no password to store.
  cd /
  [[ $(runuser -u postgres -- psql -qtAc "SELECT 1 FROM pg_roles WHERE rolname = '$APP'") == 1 ]] ||
    runuser -u postgres -- createuser "$APP"
  [[ $(runuser -u postgres -- psql -qtAc "SELECT 1 FROM pg_database WHERE datname = '$APP'") == 1 ]] ||
    runuser -u postgres -- createdb --owner="$APP" --encoding=UTF8 --locale=C.UTF-8 --template=template0 "$APP"

  say "Installing the app"
  fetch "$1"
  copy_program
  if [[ ! -e $ENV_FILE ]]; then
    cat >"$ENV_FILE" <<CONF
# Restart after changes: systemctl restart $APP
PGHOST=/var/run/postgresql
PGUSER=$APP
PGDATABASE=$APP
DATA_DIR=$DATA
LISTEN_ADDR=:8080
# Public address, needed for SSO behind a reverse proxy:
#BASE_URL=https://verbrauch.example.org
# Set to true only if all requests come through a reverse proxy:
#TRUST_PROXY=true
CONF
  fi
  chown root:"$APP" "$ENV_FILE"
  chmod 640 "$ENV_FILE"

  cat >/etc/systemd/system/$APP.service <<UNIT
[Unit]
Description=VerbrauchsTracker
After=network.target postgresql.service
Wants=postgresql.service

[Service]
User=$APP
EnvironmentFile=$ENV_FILE
ExecStart=$OPT/$APP
Restart=on-failure
RestartSec=3
StateDirectory=$APP
StateDirectoryMode=0750
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true

[Install]
WantedBy=multi-user.target
UNIT

  cat >/usr/local/bin/update <<CMD
#!/bin/sh
exec $OPT/container.sh update "\$@"
CMD
  cat >/usr/local/bin/$APP <<CMD
#!/bin/sh
# Runs maintenance commands with the settings of the service, for example:
#   $APP reset-password robin
set -a
. $ENV_FILE
exec runuser -u $APP -- $OPT/$APP "\$@"
CMD
  chmod 755 /usr/local/bin/update /usr/local/bin/$APP

  systemctl daemon-reload
  systemctl enable --quiet --now $APP
  healthy || {
    journalctl -u $APP -n 20 --no-pager >&2 || true
    fail "The app did not start."
  }
  say "VerbrauchsTracker $("$OPT/$APP" version) is running"
}

update_app() {
  [[ -x $OPT/$APP ]] || fail "$APP is not installed."
  local old new dump
  fetch "${1:-}"
  old=$("$OPT/$APP" version)
  new=$("$WORK/release/$APP" version)
  if [[ $old == "$new" ]]; then
    say "Version $old is already the latest"
    return
  fi

  say "Backing up the database"
  install -d -m 700 "$BACKUPS"
  dump=$BACKUPS/$(date +%Y%m%d-%H%M%S)_$old.dump
  cd /
  (umask 077 && runuser -u postgres -- pg_dump -Fc "$APP" >"$dump") || fail "The backup failed, nothing was changed."
  cp -a "$OPT/$APP" "$WORK/previous"

  say "Updating from $old to $new"
  copy_program
  systemctl restart $APP
  if ! healthy; then
    journalctl -u $APP -n 20 --no-pager >&2 || true
    install -m 755 "$WORK/previous" "$OPT/$APP"
    systemctl restart $APP
    fail "Version $new did not start, $old was restored. Database backup: $dump"
  fi
  find "$BACKUPS" -name '*.dump' -printf '%T@ %p\n' | sort -rn | tail -n +$((KEEP_BACKUPS + 1)) | cut -d' ' -f2- |
    xargs -r -d '\n' rm --
  say "Version $new is running, the backup is $dump"
}

main() {
  [[ $EUID -eq 0 ]] || fail "Please run this as root."
  case ${1:-} in
  install)
    [[ -f ${2:-} ]] || fail "Usage: container.sh install <release.tar.gz>"
    install_app "$2"
    ;;
  update) update_app "${2:-}" ;;
  *) fail "Usage: container.sh install <release.tar.gz> | update [release.tar.gz]" ;;
  esac
}

# Everything is read before anything runs, because an update replaces this file.
main "$@"
exit
