# 🔐 CertM3 Integration with YubiCA Kit

This example demonstrates how to integrate YubiCA Kit with the CertM3 certificate management application, creating a complete PKI infrastructure for automated certificate lifecycle management.

## 🎯 **Overview**

CertM3 is a certificate management application that automates the issuance, renewal, and revocation of user certificates. When integrated with YubiCA Kit, it provides:

- **Automated Certificate Management** - Web-based certificate operations
- **Hardware Security** - Yubikey-protected root CA
- **User Self-Service** - Certificate request and renewal portal
- **Audit Trail** - Complete certificate lifecycle logging
- **Integration APIs** - RESTful API for certificate operations

## 🏗️ **Architecture**

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   CertM3 Web    │    │   CertM3 API    │    │   CertM3        │
│   Frontend      │◄──►│   Server        │◄──►│   Signer        │
│   (SPA)         │    │   (Node.js)     │    │   (Go)          │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │                        │
                                ▼                        ▼
                       ┌─────────────────┐    ┌─────────────────┐
                       │   PostgreSQL    │    │   YubiCA Kit    │
                       │   Database      │    │   User CA       │
                       │   (mTLS)        │    │   (Yubikey)     │
                       └─────────────────┘    └─────────────────┘
```

## 🔧 **Setup Process**

### **1. Prerequisites**

Ensure you have completed the basic YubiCA Kit setup:

```bash
# Verify YubiCA Kit installation
cd YubiCA-Kit
./templates/quick-start.sh

# Verify root CA and intermediate CAs are created
ls -la certs/root/
ls -la certs/intermediate/
```

### **2. Generate CertM3 Service Certificates**

```bash
# Create CertM3 service certificates directory
mkdir -p certs/services/certm3

# Generate API server certificate
openssl req -new -keyout certs/services/certm3/api-server.key \
    -out certs/services/certm3/api-server.csr \
    -subj "/CN=certm3-api-server"

# Sign with API CA
openssl ca -config config/openssl-intermediate.conf \
    -in certs/services/certm3/api-server.csr \
    -out certs/services/certm3/api-server.crt \
    -extensions server_cert

# Generate signer service certificate
openssl req -new -keyout certs/services/certm3/signer.key \
    -out certs/services/certm3/signer.csr \
    -subj "/CN=certm3-signer"

# Sign with user CA (for signing user certificates)
openssl ca -config config/openssl-intermediate.conf \
    -in certs/services/certm3/signer.csr \
    -out certs/services/certm3/signer.crt \
    -extensions client_cert

# Set permissions
chmod 600 certs/services/certm3/*.key
chmod 644 certs/services/certm3/*.crt
```

### **3. Configure CertM3 Components**

#### **CertM3 API Server Configuration**

Create `certm3-api-config.json`:

```json
{
  "server": {
    "port": 3000,
    "ssl": {
      "enabled": true,
      "cert": "/path/to/yubica-kit/certs/services/certm3/api-server.crt",
      "key": "/path/to/yubica-kit/certs/services/certm3/api-server.key",
      "ca": "/path/to/yubica-kit/certs/root/ca.crt"
    }
  },
  "database": {
    "host": "localhost",
    "port": 5432,
    "database": "certm3",
    "user": "certm3_user",
    "ssl": {
      "enabled": true,
      "cert": "/path/to/yubica-kit/certs/services/database/client.crt",
      "key": "/path/to/yubica-kit/certs/services/database/client.key",
      "ca": "/path/to/yubica-kit/certs/root/ca.crt"
    }
  },
  "signer": {
    "url": "https://localhost:3003",
    "ssl": {
      "enabled": true,
      "cert": "/path/to/yubica-kit/certs/services/certm3/api-server.crt",
      "key": "/path/to/yubica-kit/certs/services/certm3/api-server.key",
      "ca": "/path/to/yubica-kit/certs/root/ca.crt"
    }
  },
  "ca": {
    "user_ca_cert": "/path/to/yubica-kit/certs/intermediate/user-ca/ca.crt",
    "user_ca_key": "/path/to/yubica-kit/certs/intermediate/user-ca/ca.key",
    "root_ca_cert": "/path/to/yubica-kit/certs/root/ca.crt"
  }
}
```

#### **CertM3 Signer Configuration**

Create `certm3-signer-config.yaml`:

```yaml
server:
  port: 3003
  ssl:
    enabled: true
    cert: /path/to/yubica-kit/certs/services/certm3/signer.crt
    key: /path/to/yubica-kit/certs/services/certm3/signer.key
    ca: /path/to/yubica-kit/certs/root/ca.crt

ca:
  user_ca_cert: /path/to/yubica-kit/certs/intermediate/user-ca/ca.crt
  user_ca_key: /path/to/yubica-kit/certs/intermediate/user-ca/ca.key
  root_ca_cert: /path/to/yubica-kit/certs/root/ca.crt

security:
  allowed_clients:
    - /path/to/yubica-kit/certs/services/certm3/api-server.crt
  require_client_cert: true
```

### **4. Database Setup with mTLS**

#### **Create Database User and Database**

```sql
-- Connect to PostgreSQL as superuser
sudo -u postgres psql

-- Create database and user
CREATE DATABASE certm3;
CREATE USER certm3_user WITH PASSWORD 'secure_password';

-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE certm3 TO certm3_user;

-- Create certificate mapping
CREATE USER MAPPING FOR certm3_user SERVER postgres_fdw 
OPTIONS (user 'certm3_user');

-- Exit
\q
```

#### **Configure Client Certificate Authentication**

Add to `pg_hba.conf`:

```
# CertM3 API server connection
hostssl certm3 certm3_user 127.0.0.1/32 cert clientcert=1
hostssl certm3 certm3_user ::1/128 cert clientcert=1
```

### **5. Deploy CertM3 Components**

#### **Start CertM3 Signer**

```bash
# Navigate to CertM3 signer directory
cd /path/to/certm3/src/mw

# Build signer
go build -o certm3-signer cmd/certm3-signer/main.go

# Start signer with configuration
./certm3-signer -config certm3-signer-config.yaml
```

#### **Start CertM3 API Server**

```bash
# Navigate to CertM3 API directory
cd /path/to/certm3/src/api

# Install dependencies
npm install

# Start API server
npm start
```

#### **Deploy CertM3 Frontend**

```bash
# Navigate to CertM3 web directory
cd /path/to/certm3/src/web

# Build frontend
npm run build

# Deploy to web server
cp -r dist/* /var/www/certm3/
```

## 🔗 **Integration Examples**

### **Certificate Request Flow**

#### **1. User Requests Certificate**

```javascript
// Frontend JavaScript
const requestCertificate = async (userData) => {
  const response = await fetch('/api/certificates/request', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${userToken}`
    },
    body: JSON.stringify({
      commonName: userData.commonName,
      email: userData.email,
      organization: userData.organization,
      validityDays: 365
    })
  });
  
  return response.json();
};
```

#### **2. API Server Processes Request**

```typescript
// API Server TypeScript
app.post('/api/certificates/request', async (req, res) => {
  try {
    // Validate user permissions
    const user = await validateUser(req.headers.authorization);
    
    // Generate CSR
    const csr = await generateCSR(req.body);
    
    // Send to signer service
    const certificate = await signerService.signCertificate(csr);
    
    // Store in database
    await certificateRepository.create({
      userId: user.id,
      certificate: certificate,
      status: 'active',
      issuedAt: new Date(),
      expiresAt: calculateExpiry(req.body.validityDays)
    });
    
    res.json({ success: true, certificate });
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
});
```

#### **3. Signer Service Signs Certificate**

```go
// Go Signer Service
func (s *SignerService) SignCertificate(csrPEM []byte) ([]byte, error) {
    // Parse CSR
    csr, err := x509.ParseCertificateRequest(csrPEM)
    if err != nil {
        return nil, fmt.Errorf("failed to parse CSR: %v", err)
    }
    
    // Create certificate template
    template := &x509.Certificate{
        SerialNumber: big.NewInt(time.Now().UnixNano()),
        Subject:      csr.Subject,
        NotBefore:    time.Now(),
        NotAfter:     time.Now().AddDate(1, 0, 0), // 1 year
        KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
        ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
    }
    
    // Sign certificate using user CA
    certDER, err := x509.CreateCertificate(rand.Reader, template, s.userCA, csr.PublicKey, s.userCAKey)
    if err != nil {
        return nil, fmt.Errorf("failed to create certificate: %v", err)
    }
    
    return pem.EncodeToMemory(&pem.Block{
        Type:  "CERTIFICATE",
        Bytes: certDER,
    }), nil
}
```

### **Certificate Renewal Flow**

```typescript
// Automated renewal process
const renewExpiringCertificates = async () => {
  // Find certificates expiring within 30 days
  const expiringCerts = await certificateRepository.findExpiring(30);
  
  for (const cert of expiringCerts) {
    try {
      // Generate new certificate
      const newCert = await signerService.renewCertificate(cert.id);
      
      // Update database
      await certificateRepository.update(cert.id, {
        certificate: newCert,
        renewedAt: new Date(),
        expiresAt: calculateExpiry(365)
      });
      
      // Notify user
      await notificationService.sendRenewalNotification(cert.userId);
    } catch (error) {
      console.error(`Failed to renew certificate ${cert.id}:`, error);
    }
  }
};
```

## 🔍 **Verification and Testing**

### **Test Certificate Chain**

```bash
# Verify certificate chain
openssl verify -CAfile YubiCA-Kit/certs/root/ca.crt \
    -untrusted YubiCA-Kit/certs/intermediate/user-ca/ca.crt \
    YubiCA-Kit/certs/services/certm3/signer.crt
```

### **Test API Endpoints**

```bash
# Test certificate request
curl -X POST https://localhost:3000/api/certificates/request \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "commonName": "test-user",
    "email": "test@example.com",
    "organization": "Test Org",
    "validityDays": 365
  }' \
  --cert YubiCA-Kit/certs/services/certm3/api-server.crt \
  --key YubiCA-Kit/certs/services/certm3/api-server.key \
  --cacert YubiCA-Kit/certs/root/ca.crt
```

### **Test Database Connection**

```bash
# Test mTLS database connection
psql "host=localhost port=5432 dbname=certm3 user=certm3_user \
    sslmode=verify-full \
    sslcert=YubiCA-Kit/certs/services/database/client.crt \
    sslkey=YubiCA-Kit/certs/services/database/client.key \
    sslrootcert=YubiCA-Kit/certs/root/ca.crt" \
    -c "SELECT version();"
```

## 🔄 **Certificate Lifecycle Management**

### **Automated Monitoring**

```bash
# Set up monitoring cron job
echo "0 9 * * * /path/to/yubica-kit/monitoring/check-expiration.sh" | crontab -

# Set up CertM3 renewal job
echo "0 2 * * * /path/to/certm3/scripts/renew-certificates.sh" | crontab -
```

### **Certificate Revocation**

```typescript
// Revoke certificate API
app.post('/api/certificates/:id/revoke', async (req, res) => {
  try {
    const certId = req.params.id;
    
    // Revoke certificate
    await signerService.revokeCertificate(certId);
    
    // Update database
    await certificateRepository.update(certId, {
      status: 'revoked',
      revokedAt: new Date(),
      revokedBy: req.user.id
    });
    
    // Generate CRL
    await generateCRL();
    
    res.json({ success: true });
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
});
```

## 🚨 **Security Considerations**

### **Access Control**
- **Certificate-based authentication** for all service-to-service communication
- **Role-based access control** for certificate operations
- **Audit logging** for all certificate lifecycle events
- **Network segmentation** for CA components

### **Key Management**
- **Yubikey protection** for root CA private key
- **Secure storage** for intermediate CA keys
- **Key rotation** procedures for service certificates
- **Backup and recovery** procedures

### **Operational Security**
- **Monitoring** for certificate expiration and renewal
- **Automated alerts** for security events
- **Regular security audits** of certificate operations
- **Disaster recovery** procedures

## 📚 **Additional Resources**

- **[CertM3 Documentation](https://github.com/your-org/certm3)**
- **[YubiCA Kit Documentation](../docs/)**
- **[PostgreSQL mTLS Example](../postgresql-mtls/)**
- **[Certificate Authority Management](../README.md)**

## 🎯 **Benefits of Integration**

- **🔐 Hardware Security** - Yubikey-protected root CA
- **🤖 Automation** - Automated certificate lifecycle management
- **👥 User Self-Service** - Web-based certificate operations
- **📊 Audit Trail** - Complete certificate lifecycle logging
- **🔗 API Integration** - RESTful API for external systems
- **🛡️ Enterprise Ready** - Production-ready security practices

---

**YubiCA Kit** - Secure Certificate Authority Management with Yubikey Hardware Security 🔐
