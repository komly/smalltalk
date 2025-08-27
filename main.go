package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

//go:embed static/*
var staticFiles embed.FS

// Переменные для сборки (устанавливаются через ldflags)
var (
	Version   = "dev"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Разрешаем подключения с любых доменов
	},
}

type Room struct {
	ID      string
	Clients map[*websocket.Conn]bool
	mutex   sync.RWMutex
}

type Server struct {
	rooms     map[string]*Room
	mutex     sync.RWMutex
	tunnelURL string
}

type TunnelInfo struct {
	PublicURL string `json:"public_url"`
	LocalURL  string `json:"local_url"`
	Status    string `json:"status"`
}

type Message struct {
	Type   string      `json:"type"`
	RoomID string      `json:"roomId,omitempty"`
	Data   interface{} `json:"data,omitempty"`
	From   string      `json:"from,omitempty"`
	To     string      `json:"to,omitempty"`
}

func NewServer() *Server {
	return &Server{
		rooms:     make(map[string]*Room),
		tunnelURL: "",
	}
}

func (s *Server) getOrCreateRoom(roomID string) *Room {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	room, exists := s.rooms[roomID]
	if !exists {
		room = &Room{
			ID:      roomID,
			Clients: make(map[*websocket.Conn]bool),
		}
		s.rooms[roomID] = room
	}
	return room
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	roomID := vars["roomId"]

	if roomID == "" {
		http.Error(w, "Room ID is required", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	room := s.getOrCreateRoom(roomID)

	// Добавляем клиента в комнату
	room.mutex.Lock()
	room.Clients[conn] = true
	clientCount := len(room.Clients)
	room.mutex.Unlock()

	log.Printf("Client connected to room %s. Total clients: %d", roomID, clientCount)

	// Отправляем сообщение о подключении
	joinMsg := Message{
		Type:   "user-joined",
		RoomID: roomID,
	}
	s.broadcastToRoom(room, joinMsg, conn)

	// Обрабатываем сообщения от клиента
	for {
		var msg Message
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Printf("WebSocket read error: %v", err)
			break
		}

		msg.RoomID = roomID
		s.handleMessage(room, conn, msg)
	}

	// Удаляем клиента из комнаты при отключении
	room.mutex.Lock()
	delete(room.Clients, conn)
	clientCount = len(room.Clients)
	room.mutex.Unlock()

	log.Printf("Client disconnected from room %s. Remaining clients: %d", roomID, clientCount)

	// Уведомляем других клиентов об отключении
	leaveMsg := Message{
		Type:   "user-left",
		RoomID: roomID,
	}
	s.broadcastToRoom(room, leaveMsg, nil)

	// Удаляем пустую комнату
	if clientCount == 0 {
		s.mutex.Lock()
		delete(s.rooms, roomID)
		s.mutex.Unlock()
		log.Printf("Room %s deleted", roomID)
	}
}

func (s *Server) handleMessage(room *Room, sender *websocket.Conn, msg Message) {
	switch msg.Type {
	case "offer", "answer", "ice-candidate":
		// Пересылаем WebRTC сигналы другим участникам
		s.broadcastToRoom(room, msg, sender)
	default:
		log.Printf("Unknown message type: %s", msg.Type)
	}
}

func (s *Server) broadcastToRoom(room *Room, msg Message, exclude *websocket.Conn) {
	room.mutex.RLock()
	defer room.mutex.RUnlock()

	for client := range room.Clients {
		if client != exclude {
			err := client.WriteJSON(msg)
			if err != nil {
				log.Printf("Error broadcasting message: %v", err)
				client.Close()
				delete(room.Clients, client)
			}
		}
	}
}

func (s *Server) createRoom(w http.ResponseWriter, r *http.Request) {
	roomID := uuid.New().String()

	baseURL := s.getBaseURL(r)
	roomPath := fmt.Sprintf("/room/%s", roomID)

	response := map[string]string{
		"roomId":    roomID,
		"url":       roomPath,
		"fullUrl":   baseURL + roomPath,
		"publicUrl": s.getPublicURL() + roomPath,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Server) getBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s", scheme, r.Host)
}

func (s *Server) getPublicURL() string {
	if s.tunnelURL != "" {
		return s.tunnelURL
	}
	return "http://localhost:8080" // fallback
}

func (s *Server) getTunnelInfo(w http.ResponseWriter, r *http.Request) {
	info := TunnelInfo{
		PublicURL: s.getPublicURL(),
		LocalURL:  "http://localhost:8080",
		Status:    "active",
	}

	if s.tunnelURL == "" {
		info.Status = "local_only"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

func (s *Server) getVersion(w http.ResponseWriter, r *http.Request) {
	version := map[string]string{
		"version":    Version,
		"build_time": BuildTime,
		"git_commit": GitCommit,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(version)
}

func (s *Server) serveRoom(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	roomID := vars["roomId"]

	if roomID == "" {
		http.Error(w, "Room ID is required", http.StatusBadRequest)
		return
	}

	// Читаем HTML файл из встроенных ресурсов
	htmlContent, err := staticFiles.ReadFile("static/room.html")
	if err != nil {
		http.Error(w, "Room template not found", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.Write(htmlContent)
}

// startNgrokTunnel запускает ngrok туннель для локального сервера
func (s *Server) startNgrokTunnel(port string) {
	// Проверяем, установлен ли ngrok
	if !isNgrokInstalled() {
		log.Println("ngrok не установлен. Работаем только локально.")
		log.Println("Для установки ngrok: https://ngrok.com/download")
		return
	}

	// Проверяем, настроен ли ngrok
	if !isNgrokConfigured() {
		log.Println("ngrok не настроен. Работаем только локально.")
		log.Println("Для настройки выполните: ngrok config add-authtoken YOUR_TOKEN")
		log.Println("Получить токен можно на: https://dashboard.ngrok.com/get-started/your-authtoken")
		return
	}

	log.Println("Запуск ngrok туннеля...")

	// Запускаем ngrok в фоне
	go s.runNgrokProcess(port)

	// Даем время ngrok запуститься и получаем URL через API
	go func() {
		time.Sleep(5 * time.Second)
		for i := 0; i < 10; i++ {
			if s.getNgrokURL() {
				return
			}
			time.Sleep(2 * time.Second)
		}
		log.Println("Не удалось получить публичный URL от ngrok")
	}()
}

func (s *Server) runNgrokProcess(port string) {
	cmd := exec.Command("ngrok", "http", port, "--log=stdout")

	// Перенаправляем stderr для отладки
	stderr, err := cmd.StderrPipe()
	if err != nil {
		log.Printf("Ошибка создания stderr pipe: %v", err)
		return
	}

	// Запускаем процесс
	if err := cmd.Start(); err != nil {
		log.Printf("Ошибка запуска ngrok: %v", err)
		return
	}

	// Читаем stderr в фоне
	go func() {
		buf := make([]byte, 1024)
		for {
			n, err := stderr.Read(buf)
			if err != nil {
				return
			}
			output := string(buf[:n])
			if strings.Contains(output, "ERROR") {
				log.Printf("ngrok error: %s", strings.TrimSpace(output))
			}
		}
	}()

	// Ждем завершения процесса
	if err := cmd.Wait(); err != nil {
		log.Printf("ngrok процесс завершился с ошибкой: %v", err)
	}
}

func isNgrokInstalled() bool {
	_, err := exec.LookPath("ngrok")
	return err == nil
}

func isNgrokConfigured() bool {
	// Проверяем, есть ли конфигурация ngrok
	cmd := exec.Command("ngrok", "config", "check")
	err := cmd.Run()
	return err == nil
}

func (s *Server) getNgrokURL() bool {
	// Пытаемся получить URL через ngrok API
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://localhost:4040/api/tunnels")
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	var result struct {
		Tunnels []struct {
			PublicURL string `json:"public_url"`
			Proto     string `json:"proto"`
		} `json:"tunnels"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false
	}

	for _, tunnel := range result.Tunnels {
		if tunnel.Proto == "https" {
			s.tunnelURL = tunnel.PublicURL
			log.Printf("🌐 Публичный URL получен: %s", s.tunnelURL)
			return true
		}
	}

	return false
}

func main() {
	server := NewServer()

	r := mux.NewRouter()

	// API endpoints
	r.HandleFunc("/api/create-room", server.createRoom).Methods("POST")
	r.HandleFunc("/api/tunnel-info", server.getTunnelInfo).Methods("GET")
	r.HandleFunc("/api/version", server.getVersion).Methods("GET")
	r.HandleFunc("/ws/{roomId}", server.handleWebSocket)

	// Static pages
	r.HandleFunc("/room/{roomId}", server.serveRoom).Methods("GET")

	// Главная страница
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		htmlContent, err := staticFiles.ReadFile("static/index.html")
		if err != nil {
			http.Error(w, "Index page not found", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write(htmlContent)
	}).Methods("GET")

	// Статические файлы
	r.PathPrefix("/static/").Handler(http.FileServer(http.FS(staticFiles)))

	port := "8080"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	// Запускаем ngrok туннель если работаем локально
	if os.Getenv("ENVIRONMENT") != "production" {
		go server.startNgrokTunnel(port)
	}

	log.Printf("SmallTalk %s (build: %s, commit: %s)", Version, BuildTime, GitCommit)
	log.Printf("Server starting on port %s", port)
	log.Printf("Open http://localhost:%s in your browser", port)

	srv := &http.Server{
		Handler:      r,
		Addr:         ":" + port,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	log.Fatal(srv.ListenAndServe())
}
