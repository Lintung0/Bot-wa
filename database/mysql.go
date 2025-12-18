package database

import (
	"fmt"
	"log"
	"database/sql"
	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

//koneksi ke database 
func InitMySQL(user, password, host, dbName string) error {
	//format DSN koneksi nya : USER:PASSWORD@tcp(HOST:PORT)/DB_NAME?parseTime=true
	 dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?parseTime=true", 
        user, password, host, dbName)

		var err error
		DB, err = sql.Open("mysql", dsn)
		if err != nil {
			return fmt.Errorf("Gagal membuka koneksi : %v", err)
		}

		// test koneksi 

		err = DB.Ping()
		if err != nil {
			return fmt.Errorf("Gagal ping database : %v", err)
		}

		DB.SetMaxOpenConns(25)
		DB.SetMaxIdleConns(25)
		DB.SetConnMaxLifetime(5 * 60)

		log.Println("✅ Koneksi MySQL berhasil")

		// Buat tabel jika belum ada

		err = createTables()
		if err != nil {
			return fmt.Errorf("Gagal membuat tabel : %v", err)
		}

		return nil
}

func createTables() error {
	query := `CREATE TABLE IF NOT EXISTS history_chat (
        id INT AUTO_INCREMENT PRIMARY KEY,
        sender_jid VARCHAR(255) NOT NULL,
        message TEXT NOT NULL,
        timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
        is_group BOOLEAN DEFAULT FALSE,
        group_jid VARCHAR(255),
        INDEX idx_sender_jid (sender_jid)
    )`

	_, err := DB.Exec(query)
	if err != nil {
		return err
	}

	log.Println("✅ Tabel history_chat siap digunakan")

	return nil
}

// simpan pesan ke history

func SaveMessage(senderJID, message string, isGroup bool, groupJID string) error {
	query := `INSERT INTO history_chat (sender_jid, message, is_group, group_jid) 
              VALUES (?, ?, ?, ?)`

	_, err := DB.Exec(query, senderJID, message, isGroup, groupJID)
	if err != nil {
		return fmt.Errorf("Gagal menyimpan pesan: %v", err)
	}
	return nil
}

func Close() {
	if DB != nil {
		DB.Close()
		log.Println("📴 Koneksi MySQL ditutup")
	}
}