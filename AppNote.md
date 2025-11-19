# 🛡️ Using a YubiKey 5 as a Hardware SSH Certificate Authority (CA)
[![License: CC BY-SA 4.0](https://img.shields.io/badge/License-CC%20BY--SA%204.0-lightgrey.svg)](https://creativecommons.org/licenses/by-sa/4.0/)

## 📑 Table of Contents
- [Core Principles](#-core-principles)
- [Workflow 1: Initial CA Setup](#-workflow-1-initial-ca-setup-one-time)
- [Workflow 2: Signing a User SSH Key](#-workflow-2-signing-a-user-ssh-key-daily)
- [Optional: Local Verification](#-optional-local-verification)
- [References](#-references)


This guide documents a best-practice workflow for using a **YubiKey** as a hardware-backed SSH Certificate Authority (CA). The goal is to leverage the YubiKey as a low-cost HSM for secure SSH key signing.

---

## ✅ Core Principles

- **Use the Right Slots**  
  - PIV standard defines identity slots (9a, 9c, 9d):  These are for personal id.
  - For CA tasks, use **Retired slots (82–95)** to keep identity slots clean.

- **Use the Right Key Type**  
  - **For CAs (Signing):** `ECCP256` — modern, fast, secure, fully supported by SSH.  
  - **For Key Wrapping (e.g., Slot 9d):** `RSA2048` — best for OpenSSL compatibility.

- **Use the Right Driver**  
  - Standardize on Yubico’s PKCS#11 driver:  
    ```bash
    export PKCS11_LIB_PATH=/usr/lib/x86_64-linux-gnu/libykcs11.so
    ```

---

## 🔑 Workflow 1: Initial CA Setup (One-Time)

Create your CA on the YubiKey:

1. **Get Management Key**  
   Decrypt your YubiKey management key and have it ready.

2. **Generate Key**  
   Generate a P-256 key in a retired slot (e.g., 82):  
   ```bash
   PUBKEY_FILE=$(mktemp)
   ykman piv keys generate -a ECCP256 --pin-policy=always --touch-policy=cached      --management-key="$MGMT_KEY" 82 "$PUBKEY_FILE"
   ```

3. **Generate Certificate**  
   Create a self-signed certificate on the card:  
   ```bash
   ykman piv certificates generate -s "CN=Your SSH CA Name" 82 "$PUBKEY_FILE"
   rm "$PUBKEY_FILE"
   ```

4. **Export CA Public Key**  
   Export the CA public key in SSH format:  
   ```bash
   ykman piv certificates export 82 - |      openssl x509 -pubkey -noout |      ssh-keygen -f /dev/stdin -i -m PKCS8 > ./ssh_ca.pub
   ```

---

## 👤 Workflow 2: Signing a User SSH Key (Daily)

When a user needs an SSH certificate:

1. **Receive Request**  
   - Public key file (e.g., `new-hire_id_ed25519.pub`)  
   - Contact info  
   - Principals (e.g., `new-hire`, `git-admin`)

2. **Validate Request**  
   - Check ITSM ticket  
   - Verify identity (video call, ID check)  
   - Confirm authorized principals

3. **Sign the Key**  
   ```bash
   export PKCS11_LIB_PATH="/usr/lib/x86_64-linux-gnu/libykcs11.so"

   ssh-keygen -s ./ssh_ca.pub               -D $PKCS11_LIB_PATH               -I "Key for new-hire (Ticket-12345)"               -n "new-hire,git-admin"               -V +8w               ./new-hire_id_ed25519.pub
   ```
   - `-s ./ssh_ca.pub`: CA key  
   - `-D $PKCS11_LIB_PATH`: PKCS#11 driver  
   - `-I`: Unique Key ID  
   - `-n`: Principals  
   - `-V +8w`: Validity (8 weeks)

4. **Deliver Certificate**  
   Send `new-hire_id_ed25519-cert.pub` securely to the user.

---

## ✅ Optional: Local Verification

```bash
# Check cert contents
ssh-keygen -L -f ./new-hire_id_ed25519-cert.pub

# Check signing CA fingerprint
ssh-keygen -L -f ./new-hire_id_ed25519-cert.pub | grep 'Signing CA:'

# Check CA fingerprint
ssh-keygen -l -f ./ssh_ca.pub
```

---

### 📚 References
- https://developers.yubico.com/yubico-piv-tool/
- https://man.openbsd.org/ssh-keygen#CERTIFICATES
