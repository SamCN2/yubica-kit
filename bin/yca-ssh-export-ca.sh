#!/usr/bin/env ksh
#
# Extracts the public key from a YubiKey PIV slot and converts
# it to the OpenSSH public key format.
#
# Usage: ./export-ssh-ca.ksh <SLOT_ID> <OUTPUT_FILE>
#

set -e
# --- Functions ---
usage() {
    print "Usage: $0 <SLOT_ID> <OUTPUT_FILE>"
    print "  Example: $0 82 ./ssh_ca.pub"
    exit 1
}

# --- Validation ---
if [[ "$1" == "-h" || "$1" == "--help" ]]; then
    usage
fi

if [[ $# -ne 2 ]]; then
    print "Error: Incorrect arguments." >&2
    usage
fi

# --- Parameters ---
SLOT_ID=$1
OUTPUT_FILE=$2

# --- Extract and Convert ---

tmpfil=$(mktemp)
ykman piv certificates export "$SLOT_ID" - | \
  openssl x509 -pubkey -noout > ${tmpfil} &&
  ssh-keygen -i -m PKCS8 -f ${tmpfil} > "$OUTPUT_FILE"
rm $tmpfil
