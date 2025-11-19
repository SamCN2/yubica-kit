# Project: yubica – Unified Specification

## Overview
`yubica` is an opinionated CLI tool for managing SSH and X.509 Certificate Authorities backed by YubiKey PIV hardware. It provides secure, hardware-backed signing for SSH keys and X.509 certificates using PKCS#11.

---

## User Specification (CLI Design)

### Global Flags
- `--lib <path>`: Path to PKCS#11 library (default: `/usr/lib/x86_64-linux-gnu/libykcs11.so`)
- `--pin <value>`: Optional YubiKey PIN. If omitted, prompt securely.
- `--slot <slot_id>`: PIV slot to operate on (e.g., `82`, `9a`, `84`). Accepts hex or int.

---

### Commands

#### extract
Extracts the X.509 certificate from a slot and converts its public key to OpenSSH format.

**Usage:**
```
yubica extract [--out <file>]
```

**Arguments:**
- `--out`: Optional output file path. Defaults to stdout.

**Example:**
```
yubica extract --slot 82 > ssh_ca_daily.pub
```

---

#### sign-ssh
Signs a user’s SSH public key using the hardware CA.

**Usage:**
```
yubica sign-ssh --in <user_pubkey> --principals <list> [flags]
```

**Arguments:**
- `--in`: Path to user’s public key file.
- `--principals`: Comma-separated list of logins.
- `--id`: Optional Key ID string. Defaults to SHA256 fingerprint.
- `--ttl`: Optional validity period (default: 52w).
- `--out`: Optional output path for the certificate.

**Example:**
```
yubica sign-ssh --slot 82 --in ~/id_ed25519.pub --principals "prod,dev" --ttl 24h
```

---

#### sign-x509
Signs a PKCS#10 CSR using a hardware-backed Root CA.

**Usage:**
```
yubica sign-x509 --csr <csr_file> --profile <profile_name> [flags]
```

**Arguments:**
- `--csr`: Path to PEM-encoded CSR file.
- `--profile`: Signing profile (`intermediate`, `leaf`).
- `--ttl`: Validity period (e.g., `10y`, `5y`).
- `--out`: Optional output file for signed certificate.

**Example:**
```
yubica sign-x509 --slot 84 --csr ./certm3_intermediate.csr --profile intermediate --ttl 5y
```

---

## Developer Specification

### Language & Environment
- Go 1.21+
- Primary OS: Linux; Secondary: macOS/Windows

### Required Libraries
- PKCS#11: `github.com/miekg/pkcs11`
- SSH: `golang.org/x/crypto/ssh`
- X.509: `crypto/x509`
- CLI: `github.com/spf13/cobra` (recommended)

---

### Core Component: PKCS11Signer
A Go struct (e.g., `YubiSigner`) that bridges PKCS#11 hardware keys with Go’s crypto interfaces:
- Implements `ssh.Signer` for SSH signing
- Implements `crypto.Signer` for X.509 signing

**Responsibilities:**
- Load PKCS#11 library, open session, login
- Locate key in slot, read cert, parse public key
- Implement `Sign` method:
  - Use `C_SignInit` and `C_Sign`
  - Convert raw ECDSA signatures to ASN.1 or SSH wire format as needed

---

### Logic Flows

#### extract
- Initialize PKCS#11
- Read cert from slot
- Parse into `x509.Certificate`
- Convert to SSH format (`ssh.MarshalAuthorizedKey`)
- Output to file/stdout

#### sign-ssh
- Parse user pubkey
- Construct `ssh.Certificate`
- Apply principals, TTL, KeyID
- Sign using `YubiSigner`
- Output signed cert

#### sign-x509
- Parse CSR (`x509.ParseCertificateRequest`)
- Validate CSR signature
- Read Root CA cert for issuer details
- Build `x509.Certificate` template:
  - Subject/PublicKey from CSR
  - Issuer from Root CA
  - Serial: 128-bit random
  - Validity: based on `--ttl`
- Apply profile:
  - **Intermediate**: `CA:TRUE`, `KeyUsage: CertSign, CRLSign`
  - **Leaf**: `CA:FALSE`, `KeyUsage: DigitalSignature, KeyEncipherment`
- Sign with `x509.CreateCertificate` using `YubiSigner`
- Output PEM

---

### Safety Rails
- **Do Not Copy Extensions blindly**: Profiles define extensions; CSR is untrusted.
- **Validate CSR signature** before signing.
- **Force Serial Randomness**: Use full 128-bit random serial numbers.
- **Never export private keys**: All signing must occur in hardware.

---

## Architecture Diagram (Mermaid)
```mermaid
flowchart TD
    A[PKCS11Signer<br/>Core Hardware Signing Component] --> B[sign-x509<br/>YubiKey X.509 Certificate Signing]
    A --> C[sign-ssh<br/>YubiKey SSH Key Signing]
```
