# Database Sync Application

Aplikasi Go untuk sinkronisasi data antar dua database server dengan penjadwalan otomatis.

## 🎯 Fitur

- ✅ Koneksi ke 2 database server (MySQL/SQL Server)
- ✅ Job scheduler dengan interval yang bisa dikonfigurasi
- ✅ Membaca query SELECT dan INSERT dari file `.sql`
- ✅ Logging yang mudah dibaca dengan emoji
- ✅ Support MySQL dan Microsoft SQL Server
- ✅ Graceful shutdown
- ✅ Docker environment untuk testing
- ✅ Compiled executable untuk Windows

## 📁 Struktur Project

```
dbsync/
├── main.go                      # Aplikasi utama
├── go.mod                       # Dependencies
├── go.sum                       # Checksums
├── .env.example                 # Template konfigurasi
├── Dockerfile                   # Container image
├── docker-compose.yml           # Orchestration
├── queries/                     # Folder query files
│   ├── users.sql               # Contoh query sync users
│   └── products.sql            # Contoh query sync products
└── init-scripts/               # Database initialization
    ├── source/
    │   └── 01-init.sql         # Setup source database
    └── dest/
        └── 01-init.sql         # Setup destination database
```

## 🚀 Quick Start

### 1. Setup dengan Docker (Recommended untuk Testing)

```bash
# Clone atau extract project
cd dbsync

# Start semua services (2 database + aplikasi)
docker-compose up -d

# Lihat logs
docker-compose logs -f dbsync_app

# Stop services
docker-compose down
```

### 2. Build untuk Windows

```bash
# Install dependencies
go mod download

# Build untuk Windows
GOOS=windows GOARCH=amd64 go build -o dbsync.exe main.go

# Atau dari Windows langsung
go build -o dbsync.exe main.go
```

### 3. Jalankan Standalone

```bash
# Copy .env.example ke .env
cp .env.example .env

# Edit .env sesuai kebutuhan
nano .env

# Export environment variables (Linux/Mac)
export $(cat .env | xargs)

# Atau di Windows PowerShell
Get-Content .env | ForEach-Object {
    $name, $value = $_.split('=')
    Set-Content env:\$name $value
}

# Jalankan aplikasi
./dbsync.exe
```

## ⚙️ Konfigurasi

Edit file `.env`:

```env
# Source Database
SOURCE_DB_DRIVER=mysql              # mysql atau sqlserver
SOURCE_DB_HOST=localhost
SOURCE_DB_PORT=3306
SOURCE_DB_USER=root
SOURCE_DB_PASS=password
SOURCE_DB_NAME=source_db

# Destination Database  
DEST_DB_DRIVER=mysql
DEST_DB_HOST=localhost
DEST_DB_PORT=3307
DEST_DB_USER=root
DEST_DB_PASS=password
DEST_DB_NAME=dest_db

# Job Settings
JOB_INTERVAL_SECONDS=60            # Interval dalam detik
QUERIES_PATH=./queries             # Folder query files
```

### Untuk SQL Server

```env
SOURCE_DB_DRIVER=sqlserver
SOURCE_DB_HOST=localhost
SOURCE_DB_PORT=1433
# ... dst
```

## 📝 Format File Query

Buat file `.sql` di folder `queries/`. Format:

```sql
-- SELECT QUERY
SELECT id, name, email, created_at 
FROM users 
WHERE created_at > DATE_SUB(NOW(), INTERVAL 1 DAY)

-- INSERT QUERY
INSERT INTO users_backup (id, name, email, created_at) 
VALUES (?, ?, ?, ?)
ON DUPLICATE KEY UPDATE 
  name = VALUES(name),
  email = VALUES(email)
```

**Aturan:**
- File harus dipisah dengan `-- INSERT QUERY`
- Bagian atas adalah SELECT query
- Bagian bawah adalah INSERT query
- Gunakan `?` sebagai placeholder untuk values
- Urutan kolom SELECT harus sesuai dengan urutan `?` di INSERT

## 📊 Contoh Log Output

```
╔═══════════════════════════════════════╗
║   Database Sync Application v1.0      ║
║   Sync data antar database server     ║
╚═══════════════════════════════════════╝

🚀 Memulai aplikasi Database Sync...
📋 Memuat konfigurasi dari environment variables...
   Source DB: root@localhost:3306/source_db
   Destination DB: root@localhost:3307/dest_db
   Job Interval: 1m0s
🔌 Menghubungkan ke database...
   Menghubungkan ke SOURCE database (mysql)...
   ✓ Source database terhubung
   Menghubungkan ke DESTINATION database (mysql)...
   ✓ Destination database terhubung
📂 Memuat jobs dari folder: ./queries
   ✓ Loaded job: users
   ✓ Loaded job: products
✅ Berhasil memuat 2 job(s)
⏰ Scheduler berjalan dengan interval 1m0s
▶️  Menjalankan jobs...
   [1/2] Memproses job: users
      📊 Ditemukan 5 record
      💾 Berhasil insert 5/5 record
   ✅ Job users berhasil
   [2/2] Memproses job: products
      📊 Ditemukan 5 record
      💾 Berhasil insert 5/5 record
   ✅ Job products berhasil
✅ Semua jobs selesai dalam 234ms
```

## 🔧 Testing

### Test dengan Docker

```bash
# Start environment
docker-compose up -d

# Cek data source
docker exec -it dbsync_source mysql -uroot -ppassword source_db -e "SELECT * FROM users;"

# Cek data destination (setelah sync)
docker exec -it dbsync_dest mysql -uroot -ppassword dest_db -e "SELECT * FROM users_backup;"

# Tambah data baru ke source
docker exec -it dbsync_source mysql -uroot -ppassword source_db -e "INSERT INTO users (name, email) VALUES ('Test User', 'test@example.com');"

# Tunggu interval sync, lalu cek destination
```

### Manual Testing

```bash
# Connect ke source MySQL
mysql -h localhost -P 3306 -u root -ppassword source_db

# Connect ke destination MySQL
mysql -h localhost -P 3307 -u root -ppassword dest_db
```

## 🐛 Troubleshooting

### Database Connection Failed
- Pastikan database sudah running
- Cek credentials di `.env`
- Untuk SQL Server, pastikan TCP/IP protocol enabled

### Query File Not Found
- Pastikan folder `queries` ada
- Cek `QUERIES_PATH` di konfigurasi
- File harus berekstensi `.sql`

### Insert Failed
- Cek format query (urutan kolom dan placeholder)
- Pastikan tabel destination sudah ada
- Cek constraint (primary key, unique, dll)

## 📦 Dependencies

- `gorm.io/gorm` - ORM
- `gorm.io/driver/mysql` - MySQL driver
- `gorm.io/driver/sqlserver` - SQL Server driver

## 📄 License

MIT License - Silakan digunakan dan dimodifikasi sesuai kebutuhan.

## 👨‍💻 Development

```bash
# Install dependencies
go mod tidy

# Run dengan hot reload (install air)
go install github.com/cosmtrek/air@latest
air

# Format code
go fmt ./...

# Run tests
go test ./...
```

## 🎯 Production Tips

1. **Gunakan connection pooling** (sudah configured di code)
2. **Monitor logs** untuk deteksi error
3. **Backup data** sebelum production
4. **Test query** terlebih dahulu di development
5. **Set interval** yang reasonable (jangan terlalu cepat)
6. **Gunakan indexed columns** di WHERE clause
7. **Handle duplicate keys** dengan `ON DUPLICATE KEY UPDATE`

## 🔐 Security

- Jangan commit file `.env`
- Gunakan environment variables untuk production
- Restrict database user permissions
- Gunakan SSL/TLS untuk koneksi database
- Rotate passwords secara berkala