#!/bin/ksh
#
# Generates a 'metadata.json' file for a specific PIV slot
# by querying the YubiKey.
#
# Usage: ./generate_slot_metadata.ksh <SLOT_ID>
# Example: ./generate_slot_metadata.ksh 82
#
set -e

SLOT_ID=$1
SLOT_NAME=""

if [[ -z "$SLOT_ID" ]]; then
  print "Error: No slot ID provided." >&2
  print "Usage: $0 <SLOT_ID> (e.g., 82, 9a, 9d)" >&2
  exit 1
fi

# --- 1. Get Key Info ---
# We have to run this command and capture its output
KEY_INFO=$(ykman piv keys info $SLOT_ID)

# Parse the key info using awk
ALGO=$(print "$KEY_INFO" | awk -F': ' '/Algorithm/ {print $2}')
PIN_POLICY=$(print "$KEY_INFO" | awk -F': ' '/PIN required/ {print $2}')
TOUCH_POLICY=$(print "$KEY_INFO" | awk -F': ' '/Touch required/ {print $2}')

# --- 2. Get Certificate Info ---
# This command lists all certs. We find the one for our slot.
CERT_CN=$(ykman piv info | nawk -F: 'BEGIN { myslot=0 } $1 ~ /.*'${SLOT_ID}'.*/ { myslot=1 }  $1 ~ /Subject DN/  { if (myslot) print $2 ; myslot = 0}')


# --- 3. Build the JSON ---
# Use printf for clean, reliable JSON output
printf '{\n'
printf '  "slot_id": "%s",\n' ${SLOT_ID}
printf '  "subject_cn": "%s",\n' "${CERT_CN}"
printf '  "key_type": "%s",\n' ${ALGO}
printf '  "pin_policy": "%s",\n' ${PIN_POLICY}
printf '  "touch_policy": "%s"\n' ${TOUCH_POLICY}
printf '}\n'
