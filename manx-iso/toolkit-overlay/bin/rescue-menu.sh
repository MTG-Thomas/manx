#!/bin/sh
# MANX rescue menu — Tier-1 view (whiptail). Same action surface as `manx <verb>`.
# Every menu entry calls the SAME implementation as `manx <verb>` (spec §10.8 parity).
# Destructive verbs keep the --i-know gate here, and write audit rows via manx.
# SPDX-License-Identifier: AGPL-3.0-or-later
set -eu
OUT=/toolkit/out; mkdir -p "$OUT"

banner() {
  echo "MANX rescue menu"
  echo "scratch: $(df -h /toolkit 2>/dev/null | tail -1 | awk '{print $4}') available"
}

ask_i_know() {
  # $1 = label
  whiptail --title "destructive: $1" \
    --defaultno --yesno "This is a DESTRUCTIVE verb.\nIt requires explicit confirmation (spec §10.8).\nProceed?" 12 60
}

menu_error() {
  printf '%s\n' "$1" >&2
  whiptail --msgbox "$1" 12 60 || :
}

run_verb() {
  danger=$(manx --check-danger "$1") || {
    rc=$?
    menu_error "Cannot check '$1' (rc=$rc). Action not run."
    return "$rc"
  }
  case "$danger" in
    safe) ;;
    danger)
      ask_i_know "$1" || return "$?"
      set -- "$@" --i-know
      ;;
    *)
      menu_error "Invalid danger metadata for '$1'. Action not run."
      return 2
      ;;
  esac

  # POSIX sh reports only tee's status for a pipeline. Stream output to
  # the console (fd 3) and capture just the action's status over fd 4.
  log_rc=0
  {
    rc=$(
      exec 4>&1
      {
        action_rc=0
        manx "$@" 2>&1 3>&- 4>&- || action_rc=$?
        printf '%s\n' "$action_rc" >&4
      } | tee -a "$OUT/last-run.log" >&3 4>&-
    ) || log_rc=$?
  } 3>&1

  if [ "$log_rc" -ne 0 ]; then
    menu_error "Logging '$1' to $OUT/last-run.log failed (rc=$log_rc)."
  fi
  if [ -z "$rc" ]; then
    menu_error "No exit status received for '$1'."
    return 1
  fi
  if [ "$rc" -ne 0 ]; then
    menu_error "Action '$1' exited with rc=$rc."
    return "$rc"
  fi
  return "$log_rc"
}

MENU_LIST=$(cat <<NAV
status            one-line runtime summary (net/mesh/drivers/scratch)
detect-hw         inventory unclaimed / missing-driver hardware
collect           harvest logs, evtx, minidumps, catalog listings (read-only)
img-in            disk/volume inventory (read-only)
session           enrollment status, pairing and offline diagnostic sync
img-out           image a volume/partition to a file (destructive)
hive-inspect      read-only hive dump (hivexsh / reglookup / chntpw view)
hive-edit         SAFE offline hive edit (snapshot first, destructive)
bootstrap-drivers runtime driver fetch ladder L1 local / L2 distro / L3 vendor (mutating)
bringup-vm        qemu/OVMF bringup of the Windows guest (destructive)
net-up            bring up DHCP + drivers for the first NIC
mesh-up           join the DN/Nebula overlay with a runtime-issued cert
channel-up        tailcat fallback channel (no control plane needed)
status-tail       tail the audit log (watch what happened)
shell             drop to a rescue bash under the supervisor
NAV
)

# build the whiptail menu args from the verb list, one entry at a time
# (deliberately word-split-tagged: the loop-controlled construction is the point)
MENU_ARGS=""
while IFS= read -r line_entry; do
  verb_name=$(printf '%s' "$line_entry" | awk '{print $1}')
  verb_help=$(printf '%s' "$line_entry" | cut -d' ' -f2-)
  MENU_ARGS="$MENU_ARGS \"$(printf '%s' "$verb_name")\" \"$(printf '%s' "$verb_help")\""
done <<EOF
$MENU_LIST
EOF
last_rc=
while true; do
  banner
  # shellcheck disable=SC2086  # we control the quoting of MENU_ARGS construction
  SEL=$(eval whiptail --title '"MANX rescue menu"' --menu '"Pick an action (spec §10.8)"' 24 78 16 $MENU_ARGS 3>&1 1>&2 2>&3) || {
    menu_rc=$?
    whiptail --msgbox "Quitting the menu drops to the rescue shell. Type 'menu' to return." 10 50 || :
    exit "${last_rc:-$menu_rc}"
  }
  case "$SEL" in
    session)
      SESSION_ACTION=$(whiptail --title 'Recovery session' --menu 'Restricted enrollment only' 16 70 4 register 'Register recovery session' status 'Show pairing and session state' sync 'Synchronize pending events' record 'Record hardware diagnostic checkpoint' 3>&1 1>&2 2>&3) || continue
      set -- session "$SESSION_ACTION"
      ;;
    status|detect-hw|collect|img-in|img-out|hive-inspect|hive-edit|bootstrap-drivers|net-up|mesh-up|channel-up)
      set -- "$SEL"
      ;;
    bringup-vm) set -- bringup-windows-vm ;;
    status-tail) set -- audit tail ;;
    shell) bash; continue ;;
    *) whiptail --msgbox "unknown selection: $SEL" 10 40; continue ;;
  esac
  last_rc=0
  run_verb "$@" || last_rc=$?
done
