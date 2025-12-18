package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "os/signal"
    "syscall"
    "time"
    
    "bot-wa-lin/database"
    "bot-wa-lin/handlers"
    
    _ "github.com/go-sql-driver/mysql"
    _ "github.com/mattn/go-sqlite3"
    "github.com/skip2/go-qrcode"
    "go.mau.fi/whatsmeow"
    "go.mau.fi/whatsmeow/store/sqlstore"
    waLog "go.mau.fi/whatsmeow/util/log"
    "go.mau.fi/whatsmeow/types/events"
)

func main() {
    // ============ KONFIGURASI DATABASE ============
    // Konfigurasi MySQL untuk chat history
    mysqlUser := "root"
    mysqlPassword := "root"
    mysqlHost := "127.0.0.1:3306"
    mysqlDBName := "bot_wa_lin"
    
    // Inisialisasi koneksi MySQL untuk chat history
    err := database.InitMySQL(mysqlUser, mysqlPassword, mysqlHost, mysqlDBName)
    if err != nil {
        log.Fatalf("❌ Gagal koneksi ke MySQL: %v", err)
    }
    defer database.Close()
    
    // ============ SETUP WHATSAPP CLIENT ============
    // Setup database store untuk whatsmeow (menggunakan SQLite)
    dbLog := waLog.Stdout("Database", "DEBUG", true)
    
    // Gunakan SQLite untuk whatsmeow store
    container, err := sqlstore.New(context.Background(), "sqlite3", 
        "whatsapp_session.db?_foreign_keys=on", dbLog)
    if err != nil {
        log.Fatalf("❌ Gagal membuat store: %v", err)
    }
    
    // Setup device store
    deviceStore, err := container.GetFirstDevice(context.Background())
    if err != nil {
        log.Fatalf("❌ Gagal mendapatkan device: %v", err)
    }
    
    // Setup client WhatsApp
    clientLog := waLog.Stdout("Client", "INFO", true)
    client := whatsmeow.NewClient(deviceStore, clientLog)
    
    // ============ SETUP COMMAND HANDLER ============
    handler := &handlers.CommandHandler{
        Client: client,
    }
    
    // Register event handler
    client.AddEventHandler(func(evt interface{}) {
        switch v := evt.(type) {
        case *events.Message:
            handler.HandleMessage(v)
        }
    })
    
    // ============ KONEKSI KE WHATSAPP ============
    // Setup graceful shutdown
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()
    
    // Channel untuk sinyal shutdown
    c := make(chan os.Signal, 1)
    signal.Notify(c, os.Interrupt, syscall.SIGTERM)
    go func() {
        <-c
        fmt.Println("\n📴 Menerima sinyal shutdown...")
        cancel()
    }()
    
    // Koneksi ke WhatsApp
    if client.Store.ID == nil {
        // No ID stored, perlu login baru
        qrChan, _ := client.GetQRChannel(ctx)
        err = client.Connect()
        if err != nil {
            log.Fatalf("❌ Gagal connect: %v", err)
        }
        
        // Tampilkan QR Code di terminal
        for evt := range qrChan {
            if evt.Event == "code" {
                fmt.Println("📱 Scan QR code ini dengan WhatsApp:")
                
                // Generate QR code visual di terminal
                qr, err := qrcode.New(evt.Code, qrcode.Medium)
                if err != nil {
                    fmt.Printf("❌ Gagal generate QR: %v\n", err)
                    fmt.Printf("QR String: %s\n", evt.Code)
                } else {
                    fmt.Println(qr.ToSmallString(false))
                }
                
                // Simpan QR code sebagai file PNG (opsional)
                err = qrcode.WriteFile(evt.Code, qrcode.Medium, 256, "qrcode.png")
                if err == nil {
                    fmt.Println("💾 QR code juga disimpan sebagai 'qrcode.png'")
                }
            } else {
                fmt.Println("✅ Login berhasil!")
            }
        }
    } else {
        // Sudah login, langsung connect
        err = client.Connect()
        if err != nil {
            log.Fatalf("❌ Gagal connect: %v", err)
        }
        fmt.Println("✅ Login otomatis berhasil!")
    }
    
    // ============ JALANKAN BOT ============
    fmt.Println("🤖 Bot berjalan... Tekan Ctrl+C untuk berhenti")
    
    // Tunggu hingga context dibatalkan
    <-ctx.Done()
    
    // ============ GRACEFUL SHUTDOWN ============
    fmt.Println("⏳ Menutup koneksi...")
    
    // Beri waktu untuk proses yang sedang berjalan
    shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer shutdownCancel()
    
    // Disconnect dari WhatsApp
    client.Disconnect()
    
    // Tunggu hingga semua proses selesai
    select {
    case <-shutdownCtx.Done():
        fmt.Println("✅ Bot berhenti dengan aman")
    case <-time.After(11 * time.Second):
        fmt.Println("⚠️ Timeout saat shutdown")
    }
}