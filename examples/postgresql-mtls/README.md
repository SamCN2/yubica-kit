# 🗄️ PostgreSQL mTLS with YubiCA Kit

This example demonstrates how to use YubiCA Kit to set up mutual TLS (mTLS) authentication for PostgreSQL using the database CA.

## 🎯 **Overview**

PostgreSQL supports client certificate authentication, which provides:
- **Strong authentication** - Certificates instead of passwords
- **Encrypted connections** - TLS encryption for all traffic
- **Audit trail** - Certificate-based access logging
- **Zero trust** - Certificate validation on every connection

## 🔧 **Setup Process**

### **1. Generate Database Certificates**

Using the database CA from YubiCA Kit:

```bash
# Create database service certificates directory
mkdir -p certs/services/database

# Generate server certificate
openssl req -new -keyout certs/services/database/server.key \
    -out certs/services/database/server.csr \
    -subj "/CN=postgres-server"

# Sign with database CA
openssl ca -config config/openssl-intermediate.conf \
    -in certs/services/database/server.csr \
    -out certs/services/database/server.crt \
    -extensions server_cert

# Generate client certificate
openssl req -new -keyout certs/services/database/client.key \
    -out certs/services/database/client.csr \
    -subj "/CN=app-db-client"

# Sign with database CA
openssl ca -config config/openssl-intermediate.conf \
    -in certs/services/database/client.csr \
    -out certs/services/database/client.crt \
    -extensions client_cert

# Set permissions
chmod 600 certs/services/database/*.key
chmod 644 certs/services/database/*.crt
```

### **2. Install Certificates**

```bash
# Create PostgreSQL SSL directory
sudo mkdir -p /etc/postgresql/ssl

# Copy certificates
sudo cp certs/services/database/server.crt /etc/postgresql/ssl/
sudo cp certs/services/database/server.key /etc/postgresql/ssl/
sudo cp certs/root/ca.crt /etc/postgresql/ssl/

# Set ownership and permissions
sudo chown postgres:postgres /etc/postgresql/ssl/*
sudo chmod 600 /etc/postgresql/ssl/*.key
sudo chmod 644 /etc/postgresql/ssl/*.crt
```

### **3. Configure PostgreSQL**

#### **postgresql.conf**
```ini
# SSL Configuration
ssl = on
ssl_cert_file = '/etc/postgresql/ssl/server.crt'
ssl_key_file = '/etc/postgresql/ssl/server.key'
ssl_ca_file = '/etc/postgresql/ssl/ca.crt'
ssl_crl_file = '/etc/postgresql/ssl/ca.crl'

# SSL Protocol Settings
ssl_min_protocol_version = 'TLSv1.2'
ssl_ciphers = 'HIGH:MEDIUM:+3DES:!aNULL'

# Logging for SSL connections
log_connections = on
log_disconnections = on
log_line_prefix = '%t [%p]: [%l-1] user=%u,db=%d,app=%a,client=%h '
```

#### **pg_hba.conf**
```
# Local connections (development)
local   all             all                                     peer

# SSL connections with client certificate authentication
hostssl all             all             0.0.0.0/0              cert clientcert=1
hostssl all             all             ::/0                    cert clientcert=1

# Local SSL connections
hostssl all             all             127.0.0.1/32           cert clientcert=1
hostssl all             all             ::1/128                 cert clientcert=1
```

### **4. Restart PostgreSQL**

```bash
# Restart PostgreSQL to apply changes
sudo systemctl restart postgresql

# Verify SSL is enabled
sudo -u postgres psql -c "SHOW ssl;"
```

## 🔗 **Client Configuration**

### **Connection String**
```bash
# Using psql with client certificate
psql "host=localhost port=5432 dbname=mydb user=myuser \
    sslmode=verify-full \
    sslcert=/path/to/client.crt \
    sslkey=/path/to/client.key \
    sslrootcert=/path/to/ca.crt"
```

### **Environment Variables**
```bash
export PGSSLCERT=/path/to/client.crt
export PGSSLKEY=/path/to/client.key
export PGSSLROOTCERT=/path/to/ca.crt
export PGSSLMODE=verify-full

psql -h localhost -p 5432 -d mydb -U myuser
```

### **Application Configuration**

#### **Python (psycopg2)**
```python
import psycopg2

conn = psycopg2.connect(
    host="localhost",
    port="5432",
    database="mydb",
    user="myuser",
    sslmode="verify-full",
    sslcert="/path/to/client.crt",
    sslkey="/path/to/client.key",
    sslrootcert="/path/to/ca.crt"
)
```

#### **Node.js (pg)**
```javascript
const { Client } = require('pg');

const client = new Client({
  host: 'localhost',
  port: 5432,
  database: 'mydb',
  user: 'myuser',
  ssl: {
    rejectUnauthorized: true,
    cert: fs.readFileSync('/path/to/client.crt'),
    key: fs.readFileSync('/path/to/client.key'),
    ca: fs.readFileSync('/path/to/ca.crt')
  }
});
```

## 🔍 **Verification**

### **Test Connection**
```bash
# Test with client certificate
psql "host=localhost port=5432 dbname=postgres user=postgres \
    sslmode=verify-full \
    sslcert=certs/services/database/client.crt \
    sslkey=certs/services/database/client.key \
    sslrootcert=certs/root/ca.crt" \
    -c "SELECT version();"
```

### **Check SSL Status**
```sql
-- Check SSL connection status
SELECT version(), ssl, client_addr, client_port 
FROM pg_stat_ssl 
JOIN pg_stat_activity ON pg_stat_ssl.pid = pg_stat_activity.pid 
WHERE client_addr IS NOT NULL;
```

### **View Certificate Information**
```sql
-- View client certificate details
SELECT 
    client_addr,
    client_port,
    ssl,
    sslversion,
    sslcipher,
    sslcompression,
    ssl_client_dn,
    ssl_client_serial
FROM pg_stat_ssl 
JOIN pg_stat_activity ON pg_stat_ssl.pid = pg_stat_activity.pid 
WHERE client_addr IS NOT NULL;
```

## 🔄 **Certificate Renewal**

### **Server Certificate Renewal**
```bash
# Generate new server certificate
openssl req -new -key certs/services/database/server.key \
    -out certs/services/database/server-new.csr \
    -subj "/CN=postgres-server"

# Sign with database CA
openssl ca -config config/openssl-intermediate.conf \
    -in certs/services/database/server-new.csr \
    -out certs/services/database/server-new.crt \
    -extensions server_cert

# Replace certificate
sudo cp certs/services/database/server-new.crt /etc/postgresql/ssl/server.crt
sudo chown postgres:postgres /etc/postgresql/ssl/server.crt
sudo chmod 644 /etc/postgresql/ssl/server.crt

# Reload PostgreSQL
sudo systemctl reload postgresql
```

### **Client Certificate Renewal**
```bash
# Generate new client certificate
openssl req -new -key certs/services/database/client.key \
    -out certs/services/database/client-new.csr \
    -subj "/CN=app-db-client"

# Sign with database CA
openssl ca -config config/openssl-intermediate.conf \
    -in certs/services/database/client-new.csr \
    -out certs/services/database/client-new.crt \
    -extensions client_cert

# Update client certificate
cp certs/services/database/client-new.crt /path/to/client.crt
```

## 🚨 **Security Considerations**

### **Certificate Management**
- **Regular renewal** - Set up automated renewal processes
- **Revocation** - Maintain CRL for revoked certificates
- **Monitoring** - Monitor certificate expiration
- **Backup** - Secure backup of certificates and keys

### **Access Control**
- **Principle of least privilege** - Grant minimal database permissions
- **Certificate mapping** - Map certificates to database users
- **Network security** - Restrict network access to database
- **Audit logging** - Enable comprehensive logging

### **Operational Security**
- **Key protection** - Secure storage of private keys
- **Certificate validation** - Verify certificate chain
- **TLS configuration** - Use strong cipher suites
- **Regular updates** - Keep PostgreSQL and certificates updated

## 📚 **Additional Resources**

- **[PostgreSQL SSL Documentation](https://www.postgresql.org/docs/current/ssl-tcp.html)**
- **[YubiCA Kit Documentation](../docs/)**
- **[Certificate Authority Management](../README.md)**

---

**YubiCA Kit** - Secure Certificate Authority Management with Yubikey Hardware Security 🔐
