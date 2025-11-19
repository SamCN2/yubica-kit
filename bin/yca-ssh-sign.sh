#!/usr/bin/env ksh

set -e

# Get the PKCS11 variable
. /opt/yca/etc/env

CAPUB=$1
shift
IDPUB=$1
shift
principal_input="${@/\s+/,/g}"

# Usage:  $0 ca-pub-key  id-pub-key  principal_name - Sign the ssh id key with the ca, limiting its use to principal_name, if presented, else anyone with key.

echo "${principal_input}" | sed -e 's/[[:space:]]\++/,/g' | read principals
ssh-keygen -s $CAPUB -D $PKCS11_LIB_PATH -I qsilver-bg -n ${principals} -V +55w $IDPUB
