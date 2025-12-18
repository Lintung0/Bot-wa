package handlers

import (
	"bot-wa-lin/database"
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"go.mau.fi/whatsmeow"
	waProto "go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// Struct untuk Command Handler
type CommandHandler struct {
	Client *whatsmeow.Client
}

// Handler utama untuk semua pesan masuk
func (h *CommandHandler) HandleMessage(evt *events.Message) {
	// Cek jika pesan adalah pesan teks (conversation)
	if evt.Message.Conversation == nil {
		return // Abaikan pesan non-teks seperti gambar, video, dll.
	}

	// Ambil data pesan
	msg := evt.Message.GetConversation()
	sender := evt.Info.Sender.String()
	isGroup := evt.Info.IsGroup

	// Simpan ke database (log history)
	var groupJID string
	if isGroup {
		groupJID = evt.Info.Chat.String()
	}

	err := database.SaveMessage(sender, msg, isGroup, groupJID)
	if err != nil {
		fmt.Printf("⚠️ Gagal menyimpan pesan: %v\n", err)
	}

	// Cek jika pesan adalah command (dimulai dengan '/')
	if strings.HasPrefix(msg, "/") {
		h.HandleCommand(evt)
	}
}

// Handler untuk command
func (h *CommandHandler) HandleCommand(evt *events.Message) {
	msg := evt.Message.GetConversation()
	args := strings.Fields(msg) // Pisahkan command dan argumen

	if len(args) == 0 {
		return
	}

	command := strings.ToLower(args[0])
	sender := evt.Info.Sender

	// Route ke handler yang sesuai
	switch command {
	case "/start", "/help":
		h.handleHelp(sender)
	case "/ping":
		h.handlePing(sender)
	case "/stats":
		h.handleStats(sender)
	case "/quote":
		h.handleQuote(sender)
	case "/joke":
		h.handleJoke(sender)
	case "/magic8":
		h.handleMagic8(sender, args)
	case "/ascii":
		h.handleAscii(sender, args)
	case "/time":
		h.handleTime(sender)
	case "/flip":
		h.handleCoinFlip(sender)
	case "/dice":
		h.handleDice(sender)
	case "/weather":
		h.handleWeather(sender, args)
	default:
		h.handleUnknown(sender)
	}
}

// Handler untuk /start dan /help
func (h *CommandHandler) handleHelp(sender types.JID) {
	helpText := `🤖 *Bot WhatsApp - bot-wa-lin* 🤖

*📋 Perintah Dasar:*
• /start atau /help - Menu bantuan ini
• /ping - Test koneksi bot
• /stats - Statistik bot

*🎯 Perintah Keren:*
• /quote - Quote inspiratif random
• /joke - Lelucon random
• /magic8 [pertanyaan] - Magic 8-ball
• /ascii [teks] - Konversi ke ASCII art
• /time - Waktu sekarang
• /flip - Lempar koin
• /dice - Lempar dadu
• /weather [kota] - Info cuaca (demo)

Bot ini dibuat dengan Go + whatsmeow 🚀`

	h.sendMessage(sender, helpText)
}

// Handler untuk /ping
func (h *CommandHandler) handlePing(sender types.JID) {
	h.sendMessage(sender, "🏓 Pong!")
}

// Handler untuk /stats
func (h *CommandHandler) handleStats(sender types.JID) {
	statsText := `📊 *Statistik Bot*

• Status: 🟢 Online
• Platform: WhatsApp Web
• Versi: 1.0.0
• Uptime: ` + time.Now().Format("15:04:05") + `
• Dibuat dengan: Golang & whatsmeow

Bot aktif dan siap melayani! 🚀`

	h.sendMessage(sender, statsText)
}

// Handler untuk /quote
func (h *CommandHandler) handleQuote(sender types.JID) {
	quotes := []string{
		"💡 \"Kesuksesan adalah persiapan bertemu dengan kesempatan.\" - Seneca",
		"🌟 \"Jangan tunggu kesempatan, ciptakanlah!\" - George Bernard Shaw",
		"🚀 \"Masa depan milik mereka yang percaya pada keindahan mimpi mereka.\" - Eleanor Roosevelt",
		"💪 \"Kegagalan adalah kesuksesan yang tertunda.\" - William Arthur Ward",
		"🎯 \"Mulailah dari mana kamu berada, gunakan apa yang kamu punya.\" - Arthur Ashe",
		"⭐ \"Hidup adalah 10% apa yang terjadi padamu dan 90% bagaimana kamu meresponnya.\" - Charles Swindoll",
	}
	
	rand.Seed(time.Now().UnixNano())
	quote := quotes[rand.Intn(len(quotes))]
	h.sendMessage(sender, quote)
}

// Handler untuk /joke
func (h *CommandHandler) handleJoke(sender types.JID) {
	jokes := []string{
		"😂 Kenapa programmer suka kopi? Karena tanpa kopi, mereka jadi Java-Script!",
		"🤣 Apa bedanya HTML dan istri? HTML bisa di-debug!",
		"😄 Kenapa database selalu sedih? Karena dia selalu di-DROP!",
		"😆 Programmer paling romantis itu yang mana? Yang selalu commit sama kamu!",
		"🤪 Kenapa WiFi putus-putus? Karena lagi LDR sama router!",
		"😅 Apa makanan favorit programmer? Cookies dan Cache!",
	}
	
	rand.Seed(time.Now().UnixNano())
	joke := jokes[rand.Intn(len(jokes))]
	h.sendMessage(sender, joke)
}

// Handler untuk /magic8
func (h *CommandHandler) handleMagic8(sender types.JID, args []string) {
	if len(args) < 2 {
		h.sendMessage(sender, "🔮 Tanyakan sesuatu! Contoh: /magic8 Apakah hari ini beruntung?")
		return
	}
	
	answers := []string{
		"🔮 Ya, pasti!",
		"🔮 Tidak, jangan harap!",
		"🔮 Mungkin saja...",
		"🔮 Sangat mungkin!",
		"🔮 Jangan terlalu berharap",
		"🔮 Tanda-tandanya mengatakan ya",
		"🔮 Coba tanya lagi nanti",
		"🔮 Jawabannya kabur, coba lagi",
		"🔮 Pasti tidak!",
		"🔮 Kamu bisa mengandalkannya",
	}
	
	question := strings.Join(args[1:], " ")
	rand.Seed(time.Now().UnixNano())
	answer := answers[rand.Intn(len(answers))]
	
	response := fmt.Sprintf("❓ *Pertanyaan:* %s\n%s", question, answer)
	h.sendMessage(sender, response)
}

// Handler untuk /ascii
func (h *CommandHandler) handleAscii(sender types.JID, args []string) {
	if len(args) < 2 {
		h.sendMessage(sender, "🎨 Masukkan teks! Contoh: /ascii HELLO")
		return
	}
	
	text := strings.ToUpper(strings.Join(args[1:], " "))
	if len(text) > 10 {
		h.sendMessage(sender, "⚠️ Teks terlalu panjang! Maksimal 10 karakter.")
		return
	}
	
	// Simple ASCII art untuk beberapa huruf
	asciiMap := map[rune]string{
		'A': " █████ \n██   ██\n███████\n██   ██\n██   ██",
		'B': "██████ \n██   ██\n██████ \n██   ██\n██████ ",
		'C': " ██████\n██     \n██     \n██     \n ██████",
		'H': "██   ██\n██   ██\n███████\n██   ██\n██   ██",
		'I': "███████\n   ██  \n   ██  \n   ██  \n███████",
		'L': "██     \n██     \n██     \n██     \n███████",
		'O': " ██████ \n██    ██\n██    ██\n██    ██\n ██████ ",
		' ': "       \n       \n       \n       \n       ",
	}
	
	lines := make([]string, 5)
	for _, char := range text {
		if ascii, exists := asciiMap[char]; exists {
			asciiLines := strings.Split(ascii, "\n")
			for i, line := range asciiLines {
				lines[i] += line + " "
			}
		} else {
			// Default untuk karakter yang tidak ada
			for i := 0; i < 5; i++ {
				lines[i] += "██████ "
			}
		}
	}
	
	result := "🎨 *ASCII Art:*\n```\n" + strings.Join(lines, "\n") + "\n```"
	h.sendMessage(sender, result)
}

// Handler untuk /time
func (h *CommandHandler) handleTime(sender types.JID) {
	now := time.Now()
	timeText := fmt.Sprintf("🕐 *Waktu Sekarang:*\n📅 %s\n⏰ %s WIB", 
		now.Format("Monday, 2 January 2006"), 
		now.Format("15:04:05"))
	h.sendMessage(sender, timeText)
}

// Handler untuk /flip
func (h *CommandHandler) handleCoinFlip(sender types.JID) {
	rand.Seed(time.Now().UnixNano())
	result := "🪙 HEADS (Gambar)"
	if rand.Intn(2) == 1 {
		result = "🪙 TAILS (Angka)"
	}
	h.sendMessage(sender, "🎲 Melempar koin...\n"+result)
}

// Handler untuk /dice
func (h *CommandHandler) handleDice(sender types.JID) {
	rand.Seed(time.Now().UnixNano())
	result := rand.Intn(6) + 1
	diceEmoji := []string{"⚀", "⚁", "⚂", "⚃", "⚄", "⚅"}
	
	response := fmt.Sprintf("🎲 Melempar dadu...\n%s Kamu dapat: *%d*", diceEmoji[result-1], result)
	h.sendMessage(sender, response)
}

// Handler untuk /weather
func (h *CommandHandler) handleWeather(sender types.JID, args []string) {
	city := "Jakarta"
	if len(args) > 1 {
		city = strings.Join(args[1:], " ")
	}
	
	// Demo weather (dalam implementasi nyata, gunakan API cuaca)
	weathers := []string{"☀️ Cerah", "⛅ Berawan", "🌧️ Hujan", "⛈️ Badai", "🌤️ Cerah Berawan"}
	temps := []int{28, 30, 25, 27, 29}
	
	rand.Seed(time.Now().UnixNano())
	weather := weathers[rand.Intn(len(weathers))]
	temp := temps[rand.Intn(len(temps))]
	
	response := fmt.Sprintf("🌍 *Cuaca di %s:*\n%s\n🌡️ Suhu: %d°C\n💨 Angin: 5 km/h\n💧 Kelembaban: 70%%\n\n_*Demo data - gunakan API cuaca untuk data real_", 
		city, weather, temp)
	h.sendMessage(sender, response)
}

// Handler untuk command tidak dikenali
func (h *CommandHandler) handleUnknown(sender types.JID) {
	h.sendMessage(sender, "❌ Command tidak dikenali. Ketik /help untuk melihat daftar command.")
}

// Helper untuk mengirim pesan
func (h *CommandHandler) sendMessage(recipient types.JID, message string) {
	_, err := h.Client.SendMessage(context.Background(), recipient, &waProto.Message{
		Conversation: &message,
	})

	if err != nil {
		fmt.Printf("⚠️ Gagal mengirim pesan: %v\n", err)
	}
}
