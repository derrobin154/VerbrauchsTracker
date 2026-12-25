#!/usr/bin/env bash
# Creates an LXC container with VerbrauchsTracker on a Proxmox VE host.
#
#   bash -c "$(curl -fsSL https://raw.githubusercontent.com/derrobin154/VerbrauchsTracker/main/deploy/proxmox/install.sh)"
set -Eeuo pipefail

REPO=derrobin154/VerbrauchsTracker
TITLE="VerbrauchsTracker"
# A local release archive can be used instead of the latest download.
ARCHIVE=${VT_ARCHIVE:-}

CTID="" CT_HOSTNAME=verbrauchstracker CORES=1 MEMORY=512 DISK=4
STORAGE="" TEMPLATE_STORAGE="" BRIDGE=vmbr0 IP=dhcp GATEWAY="" VLAN="" ROOT_PASSWORD=""
CREATED=false

if [[ -t 1 ]]; then
  BLUE=$'\e[34m' GREEN=$'\e[32m' RED=$'\e[31m' DIM=$'\e[2m' RESET=$'\e[0m'
else
  BLUE="" GREEN="" RED="" DIM="" RESET=""
fi

WORK=$(mktemp -d)
LOG=/var/log/verbrauchstracker-install.log

step() { printf ' %s•%s %s\n' "$BLUE" "$RESET" "$*"; }
ok() { printf ' %s✓%s %s\n' "$GREEN" "$RESET" "$*"; }
fail() {
  printf ' %s✗ %s%s\n' "$RED" "$*" "$RESET" >&2
  exit 1
}

finish() {
  local status=$?
  rm -rf "$WORK"
  if ((status != 0)) && $CREATED; then
    if [[ -s $LOG ]]; then
      printf '\n%sLast lines of %s:%s\n' "$DIM" "$LOG" "$RESET" >&2
      tail -n 15 "$LOG" >&2
    fi
    if ask "The installation failed. Remove the new container $CTID again?"; then
      pct stop "$CTID" &>>"$LOG" || true
      pct destroy "$CTID" &>>"$LOG" && ok "Container $CTID removed"
    else
      printf ' Container %s was kept. Remove it with: pct destroy %s\n' "$CTID" "$CTID" >&2
    fi
  fi
}

cancelled() {
  printf ' Cancelled, nothing was changed.\n'
  exit 0
}

# --- dialogs -----------------------------------------------------------------

box() { whiptail --backtitle "$TITLE" --title "$1" "${@:2}" 3>&1 1>&2 2>&3; }
ask() { whiptail --backtitle "$TITLE" --title "$TITLE" --yesno "$1" 10 64; }
warn() { whiptail --backtitle "$TITLE" --title "$TITLE" --msgbox "$1" 10 64; }

# input <variable> <title> <text> <regex> <hint>
input() {
  local -n target=$1
  local value=$target
  while true; do
    value=$(box "$2" --inputbox "$3" 10 64 "$value") || cancelled
    [[ $value =~ ^($4)$ ]] && break
    warn "$5"
  done
  target=$value
}

# choose_storage <variable> <content type> <title>
choose_storage() {
  # shellcheck disable=SC2178 # a reference to the variable, not an array
  local -n target=$1
  local -a entries=()
  local name type status free
  while read -r name type status _ _ free _; do
    [[ $status == active ]] && entries+=("$name" "$type, $((free / 1024 / 1024)) GB free")
  done < <(pvesm status -content "$2" | tail -n +2)
  ((${#entries[@]} > 0)) || fail "No active storage accepts the content type '$2'."
  if ((${#entries[@]} == 2)); then
    target=${entries[0]}
  else
    target=$(box "$3" --menu "Where should it be stored?" 16 64 8 "${entries[@]}") || cancelled
  fi
}

free_id() { ! pct status "$1" &>/dev/null && ! qm status "$1" &>/dev/null; }

advanced() {
  local number='[1-9][0-9]*' octet='(25[0-5]|2[0-4][0-9]|1?[0-9]?[0-9])' address again
  address="$octet(\\.$octet){3}"
  while true; do
    input CTID "Container ID" "ID of the new container" '[1-9][0-9]{2,8}' "The ID must be a number from 100."
    free_id "$CTID" && break
    warn "The ID $CTID is already in use."
  done
  input CT_HOSTNAME "Name" "Host name of the container" '[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?' \
    "Use letters, digits and hyphens."
  input CORES "CPU" "Number of CPU cores" "$number" "Please enter a number."
  input MEMORY "Memory" "Memory in MB, at least 256" '25[6-9]|2[6-9][0-9]|[3-9][0-9]{2}|[1-9][0-9]{3,6}' \
    "Please enter at least 256."
  input DISK "Disk" "Disk size in GB, at least 3. Photos need about 1 MB each." '[3-9]|[1-9][0-9]{1,4}' \
    "Please enter at least 3."
  choose_storage STORAGE rootdir "Storage for the container"
  choose_storage TEMPLATE_STORAGE vztmpl "Storage for the Debian template"

  local -a bridges=()
  while read -r again; do bridges+=("$again" ""); done < <(
    find /sys/class/net -mindepth 1 -maxdepth 1 -name 'vmbr*' -printf '%f\n' | sort -V
  )
  if ((${#bridges[@]} > 2)); then
    BRIDGE=$(box "Network" --menu "Network bridge" 16 64 8 "${bridges[@]}") || cancelled
  elif ((${#bridges[@]} == 2)); then
    BRIDGE=${bridges[0]}
  fi
  input IP "Network" "IPv4 address with prefix, such as 192.168.1.50/24, or dhcp" \
    "dhcp|$address/([1-9]|[12][0-9]|3[0-2])" "Enter dhcp or an address such as 192.168.1.50/24."
  if [[ $IP != dhcp ]]; then
    input GATEWAY "Network" "Gateway, such as 192.168.1.1" "$address" "Enter an address such as 192.168.1.1."
  fi
  input VLAN "Network" "VLAN tag, or empty for none" \
    '|[1-9][0-9]{0,2}|[1-3][0-9]{3}|40[0-8][0-9]|409[0-4]' "The tag must be between 1 and 4094."
  while true; do
    ROOT_PASSWORD=$(box "Root password" --passwordbox \
      "Password for root in the container. Leave it empty to use only 'pct enter'." 10 64) || cancelled
    [[ -z $ROOT_PASSWORD ]] && break
    again=$(box "Root password" --passwordbox "Repeat the password" 10 64) || cancelled
    [[ $ROOT_PASSWORD == "$again" ]] && break
    warn "The passwords are not the same."
  done
}

summary() {
  cat <<TEXT
Container   $CTID ($CT_HOSTNAME)
CPU         $CORES
Memory      $MEMORY MB
Disk        $DISK GB on $STORAGE
Network     $IP on $BRIDGE${VLAN:+, VLAN $VLAN}

Create the container now?
TEXT
}

# --- installation ------------------------------------------------------------

check_host() {
  [[ $EUID -eq 0 ]] || fail "Please run this as root."
  command -v pveversion >/dev/null || fail "This script must run on a Proxmox VE host."
  [[ $(dpkg --print-architecture) == amd64 ]] || fail "Only amd64 hosts are supported."
  command -v whiptail >/dev/null || fail "whiptail is missing. Install it with: apt install whiptail"
}

download() {
  if [[ -n $ARCHIVE ]]; then
    cp "$ARCHIVE" "$WORK/release.tar.gz"
  else
    local name=verbrauchstracker_linux_amd64.tar.gz
    local base=https://github.com/$REPO/releases/latest/download
    curl -fsSL --retry 3 -o "$WORK/$name" "$base/$name" || fail "The release could not be downloaded."
    curl -fsSL --retry 3 -o "$WORK/SHA256SUMS" "$base/SHA256SUMS" || fail "The checksums could not be downloaded."
    (cd "$WORK" && grep -F " $name" SHA256SUMS | sha256sum --check --status) || fail "The checksum does not match."
    mv "$WORK/$name" "$WORK/release.tar.gz"
  fi
  tar -xzf "$WORK/release.tar.gz" -C "$WORK" container.sh
}

template() {
  local name
  pveam update &>>"$LOG" || true # an older list is good enough
  name=$(pveam available --section system | awk '$2 ~ /^debian-13-standard_.*amd64/ {print $2}' | sort -V | tail -n 1)
  [[ -n $name ]] || fail "Proxmox offers no Debian 13 template."
  if [[ $(pveam list "$TEMPLATE_STORAGE") != *"vztmpl/$name"* ]]; then
    pveam download "$TEMPLATE_STORAGE" "$name" &>>"$LOG" || fail "The Debian template could not be downloaded."
  fi
  TEMPLATE=$TEMPLATE_STORAGE:vztmpl/$name
}

create() {
  local net="name=eth0,bridge=$BRIDGE,ip=$IP"
  [[ -n $GATEWAY ]] && net+=",gw=$GATEWAY"
  [[ -n $VLAN ]] && net+=",tag=$VLAN"
  pct create "$CTID" "$TEMPLATE" --hostname "$CT_HOSTNAME" --ostype debian --unprivileged 1 \
    --features nesting=1 --cores "$CORES" --memory "$MEMORY" --swap 512 --rootfs "$STORAGE:$DISK" \
    --net0 "$net" --onboot 1 --timezone host \
    --description "VerbrauchsTracker, https://github.com/$REPO" &>>"$LOG" || fail "The container could not be created."
  CREATED=true
  pct start "$CTID" &>>"$LOG" || fail "The container could not be started."
}

wait_for_network() {
  local tries
  for ((tries = 0; tries < 45; tries++)); do
    pct exec "$CTID" -- getent hosts deb.debian.org &>/dev/null && return
    sleep 1
  done
  fail "The container has no network connection or no working DNS."
}

main() {
  trap finish EXIT
  trap 'exit 130' INT TERM
  check_host
  : >"$LOG"

  local mode
  mode=$(box "$TITLE" --menu "Creates a Debian container with the app and PostgreSQL." 12 64 2 \
    default "Install with default settings" \
    advanced "Choose all settings") || cancelled
  CTID=$(pvesh get /cluster/nextid)
  if [[ $mode == advanced ]]; then
    advanced
  else
    choose_storage STORAGE rootdir "Storage for the container"
    choose_storage TEMPLATE_STORAGE vztmpl "Storage for the Debian template"
  fi
  whiptail --backtitle "$TITLE" --title "Summary" --yesno "$(summary)" 16 64 || cancelled

  step "Downloading VerbrauchsTracker"
  download
  ok "VerbrauchsTracker downloaded"
  step "Preparing the Debian template"
  template
  ok "Template ready"
  step "Creating container $CTID"
  create
  ok "Container $CTID created"
  step "Waiting for the network"
  wait_for_network
  ok "Network ready"
  if [[ -n $ROOT_PASSWORD ]]; then
    printf 'root:%s\n' "$ROOT_PASSWORD" | pct exec "$CTID" -- chpasswd &>>"$LOG" ||
      fail "The root password could not be set."
  fi
  step "Installing PostgreSQL and the app, this takes a minute or two"
  pct push "$CTID" "$WORK/release.tar.gz" /root/release.tar.gz &>>"$LOG"
  pct push "$CTID" "$WORK/container.sh" /root/container.sh &>>"$LOG"
  pct exec "$CTID" -- bash /root/container.sh install /root/release.tar.gz &>>"$LOG" ||
    fail "The installation in the container failed."
  pct exec "$CTID" -- rm -f /root/release.tar.gz /root/container.sh
  ok "Installation finished"

  local address
  address=$(pct exec "$CTID" -- hostname -I | awk '{print $1}')
  printf '\n Open %shttp://%s:8080%s and create the first account.\n' "$GREEN" "$address" "$RESET"
  printf ' %sUpdate later with: pct exec %s -- update%s\n\n' "$DIM" "$CTID" "$RESET"
}

main "$@"
