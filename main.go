package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Config struct {
	SourceDB      DatabaseConfig
	DestinationDB DatabaseConfig
	JobInterval   time.Duration
	QueriesPath   string
}

type DatabaseConfig struct {
	Driver   string
	Host     string
	Port     string
	Username string
	Password string
	Database string
}

type Job struct {
	Name        string
	SelectQuery string
	InsertQuery string
}

var (
	sourceDB *gorm.DB
	destDB   *gorm.DB
	config   Config
)

func main() {
	printBanner()

	log.Println("🚀 Memulai aplikasi Database Sync...")

	err := godotenv.Load(".env")
	if err != nil {
		log.Printf("Warning: .env file not found, will use environment variables directly")
	}

	// Load konfigurasi
	if err := loadConfig(); err != nil {
		log.Fatalf("❌ Gagal memuat konfigurasi: %v", err)
	}

	// Setup koneksi database
	if err := setupDatabases(); err != nil {
		log.Fatalf("❌ Gagal setup database: %v", err)
	}
	defer closeDatabases()

	// Load jobs dari file query
	jobs, err := loadJobs()
	if err != nil {
		log.Fatalf("❌ Gagal memuat jobs: %v", err)
	}

	log.Printf("✅ Berhasil memuat %d job(s)", len(jobs))

	// Setup graceful shutdown
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Jalankan job scheduler
	ticker := time.NewTicker(config.JobInterval)
	defer ticker.Stop()

	log.Printf("⏰ Scheduler berjalan dengan interval %v", config.JobInterval)

	// Jalankan job pertama kali
	runJobs(jobs)

	for {
		select {
		case <-ticker.C:
			runJobs(jobs)
		case <-shutdown:
			log.Println("🛑 Menerima signal shutdown, menghentikan aplikasi...")
			return
		}
	}
}

func printBanner() {
	banner := `
╔═══════════════════════════════════════╗
║   Database Sync Application v1.0      ║
║   Sync data antar database server     ║
╚═══════════════════════════════════════╝
`
	fmt.Println(banner)
}

func loadConfig() error {
	log.Println("📋 Memuat konfigurasi dari environment variables...")

	config = Config{
		SourceDB: DatabaseConfig{
			Driver:   getEnv("SOURCE_DB_DRIVER", "mysql"),
			Host:     getEnv("SOURCE_DB_HOST", "localhost"),
			Port:     getEnv("SOURCE_DB_PORT", "3306"),
			Username: getEnv("SOURCE_DB_USER", "root"),
			Password: getEnv("SOURCE_DB_PASS", "password"),
			Database: getEnv("SOURCE_DB_NAME", "source_db"),
		},
		DestinationDB: DatabaseConfig{
			Driver:   getEnv("DEST_DB_DRIVER", "mysql"),
			Host:     getEnv("DEST_DB_HOST", "localhost"),
			Port:     getEnv("DEST_DB_PORT", "3307"),
			Username: getEnv("DEST_DB_USER", "root"),
			Password: getEnv("DEST_DB_PASS", "password"),
			Database: getEnv("DEST_DB_NAME", "dest_db"),
		},
		JobInterval: time.Duration(getEnvInt("JOB_INTERVAL_SECONDS", 60)) * time.Second,
		QueriesPath: getEnv("QUERIES_PATH", "./queries"),
	}

	log.Printf("   Source DB: %s@%s:%s/%s", config.SourceDB.Username, config.SourceDB.Host, config.SourceDB.Port, config.SourceDB.Database)
	log.Printf("   Destination DB: %s@%s:%s/%s", config.DestinationDB.Username, config.DestinationDB.Host, config.DestinationDB.Port, config.DestinationDB.Database)
	log.Printf("   Job Interval: %v", config.JobInterval)

	return nil
}

func setupDatabases() error {
	log.Println("🔌 Menghubungkan ke database...")

	var err error

	// Setup source database
	log.Printf("   Menghubungkan ke SOURCE database (%s)...", config.SourceDB.Driver)
	sourceDB, err = connectDB(config.SourceDB)
	if err != nil {
		return fmt.Errorf("gagal koneksi source database: %w", err)
	}
	log.Println("   ✓ Source database terhubung")

	// Setup destination database
	log.Printf("   Menghubungkan ke DESTINATION database (%s)...", config.DestinationDB.Driver)
	destDB, err = connectDB(config.DestinationDB)
	if err != nil {
		return fmt.Errorf("gagal koneksi destination database: %w", err)
	}
	log.Println("   ✓ Destination database terhubung")

	return nil
}

func connectDB(cfg DatabaseConfig) (*gorm.DB, error) {
	var dialector gorm.Dialector

	switch cfg.Driver {
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.Database)
		dialector = mysql.Open(dsn)
	case "sqlserver":
		dsn := fmt.Sprintf("sqlserver://%s:%s@%s:%s?database=%s",
			cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.Database)
		dialector = sqlserver.Open(dsn)
	default:
		return nil, fmt.Errorf("driver tidak didukung: %s", cfg.Driver)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Test koneksi
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping gagal: %w", err)
	}

	return db, nil
}

func closeDatabases() {
	if sourceDB != nil {
		if sqlDB, err := sourceDB.DB(); err == nil {
			sqlDB.Close()
		}
	}
	if destDB != nil {
		if sqlDB, err := destDB.DB(); err == nil {
			sqlDB.Close()
		}
	}
}

func loadJobs() ([]Job, error) {
	log.Printf("📂 Memuat jobs dari folder: %s", config.QueriesPath)

	if _, err := os.Stat(config.QueriesPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("folder queries tidak ditemukan: %s", config.QueriesPath)
	}

	files, err := filepath.Glob(filepath.Join(config.QueriesPath, "*.sql"))
	if err != nil {
		return nil, err
	}

	var jobs []Job
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			log.Printf("   ⚠️  Gagal membaca file %s: %v", filepath.Base(file), err)
			continue
		}

		job, err := parseJobFile(filepath.Base(file), string(content))
		if err != nil {
			log.Printf("   ⚠️  Gagal parsing file %s: %v", filepath.Base(file), err)
			continue
		}

		jobs = append(jobs, job)
		log.Printf("   ✓ Loaded job: %s", job.Name)
	}

	return jobs, nil
}

func parseJobFile(filename, content string) (Job, error) {
	parts := strings.Split(content, "-- INSERT QUERY")

	if len(parts) != 2 {
		return Job{}, fmt.Errorf("format file tidak valid, harus ada '-- INSERT QUERY' sebagai pemisah")
	}

	selectPart := strings.TrimSpace(strings.TrimPrefix(parts[0], "-- SELECT QUERY"))
	insertPart := strings.TrimSpace(parts[1])

	return Job{
		Name:        strings.TrimSuffix(filename, ".sql"),
		SelectQuery: selectPart,
		InsertQuery: insertPart,
	}, nil
}

func runJobs(jobs []Job) {
	log.Println("▶️  Menjalankan jobs...")
	startTime := time.Now()

	for i, job := range jobs {
		log.Printf("   [%d/%d] Memproses job: %s", i+1, len(jobs), job.Name)

		if err := executeJob(job); err != nil {
			log.Printf("   ❌ Job %s gagal: %v", job.Name, err)
		} else {
			log.Printf("   ✅ Job %s berhasil", job.Name)
		}
	}

	duration := time.Since(startTime)
	log.Printf("✅ Semua jobs selesai dalam %v", duration)
}

func executeJob(job Job) error {
	// Parse INSERT query untuk mendapatkan urutan kolom
	insertColumns, err := parseInsertColumns(job.InsertQuery)
	if err != nil {
		return fmt.Errorf("gagal parsing INSERT query: %w", err)
	}

	// Query data dari source database
	rows, err := sourceDB.Raw(job.SelectQuery).Rows()
	if err != nil {
		return fmt.Errorf("gagal menjalankan SELECT query: %w", err)
	}
	defer rows.Close()

	selectColumns, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("gagal mendapatkan columns: %w", err)
	}

	// Baca semua data
	var results []map[string]interface{}
	for rows.Next() {
		values := make([]interface{}, len(selectColumns))
		valuePtrs := make([]interface{}, len(selectColumns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return fmt.Errorf("gagal scan row: %w", err)
		}

		row := make(map[string]interface{})
		for i, col := range selectColumns {
			val := values[i]
			if b, ok := val.([]byte); ok {
				row[col] = string(b)
			} else {
				row[col] = val
			}
		}
		results = append(results, row)
	}

	if len(results) == 0 {
		log.Printf("      ℹ️  Tidak ada data untuk diproses")
		return nil
	}

	log.Printf("      📊 Ditemukan %d record", len(results))

	// Insert data ke destination database
	inserted := 0
	failed := 0
	for idx, row := range results {
		// Convert map ke args sesuai urutan kolom INSERT
		args := mapToOrderedArgs(row, insertColumns)

		if err := destDB.Exec(job.InsertQuery, args...).Error; err != nil {
			// Ignore duplicate errors
			if strings.Contains(err.Error(), "Duplicate") || strings.Contains(err.Error(), "UNIQUE") {
				// Skip, ini normal untuk upsert
			} else {
				failed++
				if failed <= 3 { // Hanya tampilkan 3 error pertama
					log.Printf("      ⚠️  Record #%d gagal: %v", idx+1, err)
					log.Printf("          Data: %v", row)
					log.Printf("          Args: %v", args)
				}
			}
		} else {
			inserted++
		}
	}

	if failed > 3 {
		log.Printf("      ⚠️  ... dan %d error lainnya", failed-3)
	}

	log.Printf("      💾 Berhasil insert %d/%d record", inserted, len(results))

	return nil
}

// func convertMapToArgs(data map[string]interface{}, query string) []interface{} {
// 	// Hitung berapa banyak placeholder (?) dalam query
// 	count := strings.Count(query, "?")
// 	args := make([]interface{}, count)

// 	i := 0
// 	for _, v := range data {
// 		if i >= count {
// 			break
// 		}
// 		args[i] = v
// 		i++
// 	}

// 	return args
// }

func parseInsertColumns(insertQuery string) ([]string, error) {
	// Cari bagian (column1, column2, ...) dari INSERT query
	// Format: INSERT INTO table (col1, col2) VALUES (?, ?)

	query := strings.TrimSpace(insertQuery)

	// Cari posisi kurung buka pertama setelah table name
	startIdx := strings.Index(query, "(")
	if startIdx == -1 {
		return nil, fmt.Errorf("format INSERT tidak valid, tidak ada '('")
	}

	// Cari posisi kurung tutup untuk columns
	endIdx := strings.Index(query[startIdx:], ")")
	if endIdx == -1 {
		return nil, fmt.Errorf("format INSERT tidak valid, tidak ada ')'")
	}

	// Extract kolom
	columnsPart := query[startIdx+1 : startIdx+endIdx]
	columnsPart = strings.TrimSpace(columnsPart)

	// Split by comma
	columns := strings.Split(columnsPart, ",")

	// Clean each column name
	var cleanColumns []string
	for _, col := range columns {
		col = strings.TrimSpace(col)
		col = strings.Trim(col, "`\"'[]") // Remove backticks, quotes, brackets
		if col != "" {
			cleanColumns = append(cleanColumns, col)
		}
	}

	if len(cleanColumns) == 0 {
		return nil, fmt.Errorf("tidak ada kolom ditemukan dalam INSERT query")
	}

	return cleanColumns, nil
}

func mapToOrderedArgs(data map[string]interface{}, columns []string) []interface{} {
	args := make([]interface{}, len(columns))

	for i, col := range columns {
		// Cari value dari map berdasarkan nama kolom
		if val, exists := data[col]; exists {
			args[i] = val
		} else {
			// Coba lowercase/uppercase
			found := false
			for k, v := range data {
				if strings.EqualFold(k, col) {
					args[i] = v
					found = true
					break
				}
			}
			if !found {
				args[i] = nil // Kolom tidak ditemukan, set nil
			}
		}
	}

	return args
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var result int
		if _, err := fmt.Sscanf(value, "%d", &result); err == nil {
			return result
		}
	}
	return defaultValue
}
