package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"sync"
	"time"
)

//go:embed templates/*
var templateFS embed.FS

// Employee 员工信息
type Employee struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Department string `json:"department"`
	JobNumber  string `json:"job_number"`
}

// Prize 奖项信息
type Prize struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Count    int    `json:"count"`
	Describe string `json:"describe"`
}

// Winner 中奖记录
type Winner struct {
	Employee Employee `json:"employee"`
	Prize    Prize    `json:"prize"`
	Time     string   `json:"time"`
}

// LotterySystem 抽奖系统
type LotterySystem struct {
	mu            sync.RWMutex
	employees     []Employee
	prizes        []Prize
	winners       []Winner
	drawnIDs      map[int]bool // 已抽中的员工ID
	currentPrize  int          // 当前抽奖的奖项索引
	isDrawing     bool         // 是否正在抽奖
	rollingNumber int          // 滚动显示的号码
}

var lottery *LotterySystem

func init() {
	rand.Seed(time.Now().UnixNano())
	lottery = &LotterySystem{
		drawnIDs: make(map[int]bool),
	}

	// 初始化员工数据
	lottery.employees = []Employee{
		{ID: 1, Name: "张三", Department: "技术部", JobNumber: "T001"},
		{ID: 2, Name: "李四", Department: "技术部", JobNumber: "T002"},
		{ID: 3, Name: "王五", Department: "产品部", JobNumber: "P001"},
		{ID: 4, Name: "赵六", Department: "运营部", JobNumber: "O001"},
		{ID: 5, Name: "钱七", Department: "市场部", JobNumber: "M001"},
		{ID: 6, Name: "孙八", Department: "技术部", JobNumber: "T003"},
		{ID: 7, Name: "周九", Department: "人力资源部", JobNumber: "H001"},
		{ID: 8, Name: "吴十", Department: "财务部", JobNumber: "F001"},
		{ID: 9, Name: "郑十一", Department: "技术部", JobNumber: "T004"},
		{ID: 10, Name: "陈十二", Department: "产品部", JobNumber: "P002"},
		{ID: 11, Name: "刘明", Department: "技术部", JobNumber: "T005"},
		{ID: 12, Name: "杨芳", Department: "市场部", JobNumber: "M002"},
		{ID: 13, Name: "黄强", Department: "运营部", JobNumber: "O002"},
		{ID: 14, Name: "林敏", Department: "技术部", JobNumber: "T006"},
		{ID: 15, Name: "徐丽", Department: "人力资源部", JobNumber: "H002"},
		{ID: 16, Name: "马超", Department: "技术部", JobNumber: "T007"},
		{ID: 17, Name: "朱静", Department: "财务部", JobNumber: "F002"},
		{ID: 18, Name: "胡涛", Department: "产品部", JobNumber: "P003"},
		{ID: 19, Name: "郭佳", Department: "市场部", JobNumber: "M003"},
		{ID: 20, Name: "何伟", Department: "技术部", JobNumber: "T008"},
	}

	// 初始化奖项
	lottery.prizes = []Prize{
		{ID: 1, Name: "特等奖", Count: 1, Describe: "iPhone 15 Pro Max"},
		{ID: 2, Name: "一等奖", Count: 2, Describe: "iPad Air"},
		{ID: 3, Name: "二等奖", Count: 3, Describe: "AirPods Pro"},
		{ID: 4, Name: "三等奖", Count: 5, Describe: "小米手环"},
		{ID: 5, Name: "幸运奖", Count: 10, Describe: "红包 200元"},
	}
}

// 获取未中奖的员工
func (ls *LotterySystem) getAvailableEmployees() []Employee {
	ls.mu.RLock()
	defer ls.mu.RUnlock()

	var available []Employee
	for _, emp := range ls.employees {
		if !ls.drawnIDs[emp.ID] {
			available = append(available, emp)
		}
	}
	return available
}

// 开始抽奖(开始滚动)
func (ls *LotterySystem) startDrawing() error {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	if ls.currentPrize >= len(ls.prizes) {
		return fmt.Errorf("所有奖项已抽完")
	}

	prize := ls.prizes[ls.currentPrize]
	remainCount := prize.Count - ls.getCurrentPrizeWinnerCount()

	if remainCount <= 0 {
		return fmt.Errorf("当前奖项已抽完")
	}

	// 直接在锁内计算可用员工数，避免死锁
	availableCount := 0
	for _, emp := range ls.employees {
		if !ls.drawnIDs[emp.ID] {
			availableCount++
		}
	}

	if availableCount == 0 {
		return fmt.Errorf("没有可抽奖的员工了")
	}

	ls.isDrawing = true
	return nil
}

// 停止抽奖(确定中奖者)
func (ls *LotterySystem) stopDrawing() (*Winner, error) {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	if !ls.isDrawing {
		return nil, fmt.Errorf("当前没有进行抽奖")
	}

	// 直接在锁内获取可用员工，避免死锁
	var available []Employee
	for _, emp := range ls.employees {
		if !ls.drawnIDs[emp.ID] {
			available = append(available, emp)
		}
	}

	if len(available) == 0 {
		ls.isDrawing = false
		return nil, fmt.Errorf("没有可抽奖的员工了")
	}

	// 随机选择一个员工
	winner := available[rand.Intn(len(available))]

	// 记录中奖信息
	prize := ls.prizes[ls.currentPrize]
	winnerRecord := Winner{
		Employee: winner,
		Prize:    prize,
		Time:     time.Now().Format("2006-01-02 15:04:05"),
	}

	ls.winners = append(ls.winners, winnerRecord)
	ls.drawnIDs[winner.ID] = true
	ls.isDrawing = false

	// 检查当前奖项是否抽完
	if ls.getCurrentPrizeWinnerCount() >= prize.Count {
		ls.currentPrize++
	}

	return &winnerRecord, nil
}

// 获取当前奖项已中奖人数
func (ls *LotterySystem) getCurrentPrizeWinnerCount() int {
	if ls.currentPrize >= len(ls.prizes) {
		return 0
	}

	prizeID := ls.prizes[ls.currentPrize].ID
	count := 0
	for _, w := range ls.winners {
		if w.Prize.ID == prizeID {
			count++
		}
	}
	return count
}

// 获取滚动号码
func (ls *LotterySystem) getRollingNumber() int {
	ls.mu.RLock()
	defer ls.mu.RUnlock()

	available := ls.getAvailableEmployees()
	if len(available) == 0 {
		return 0
	}

	return available[rand.Intn(len(available))].ID
}

// HTTP 处理函数

func indexHandler(w http.ResponseWriter, r *http.Request) {
	data, err := templateFS.ReadFile("templates/index.html")
	if err != nil {
		http.Error(w, "无法加载页面: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

func testHandler(w http.ResponseWriter, r *http.Request) {
	data, err := templateFS.ReadFile("templates/test.html")
	if err != nil {
		http.Error(w, "无法加载测试页面: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

// CORS 中间件
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Content-Type", "application/json")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

// API 处理函数

func statsHandler(w http.ResponseWriter, r *http.Request) {
	lottery.mu.RLock()
	total := len(lottery.employees)
	drawn := len(lottery.drawnIDs)
	lottery.mu.RUnlock()

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]int{
		"total":  total,
		"drawn":  drawn,
		"remain": total - drawn,
	})
}

func currentPrizeHandler(w http.ResponseWriter, r *http.Request) {
	lottery.mu.RLock()
	defer lottery.mu.RUnlock()

	w.WriteHeader(http.StatusOK)
	if lottery.currentPrize >= len(lottery.prizes) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"prize":        nil,
			"remain_count": 0,
		})
		return
	}

	prize := lottery.prizes[lottery.currentPrize]
	remainCount := prize.Count - lottery.getCurrentPrizeWinnerCount()

	json.NewEncoder(w).Encode(map[string]interface{}{
		"prize":        prize,
		"remain_count": remainCount,
	})
}

func winnersHandler(w http.ResponseWriter, r *http.Request) {
	lottery.mu.RLock()
	winners := lottery.winners
	lottery.mu.RUnlock()

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"winners": winners,
	})
}

func rollingNumberHandler(w http.ResponseWriter, r *http.Request) {
	number := lottery.getRollingNumber()
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]int{
		"number": number,
	})
}

func startHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "只支持POST请求",
		})
		return
	}

	err := lottery.startDrawing()
	if err != nil {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}

func stopHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "只支持POST请求",
		})
		return
	}

	winner, err := lottery.stopDrawing()
	if err != nil {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"winner":  winner,
	})
}

func main() {
	// 设置路由
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/test", testHandler)
	http.HandleFunc("/api/stats", corsMiddleware(statsHandler))
	http.HandleFunc("/api/current-prize", corsMiddleware(currentPrizeHandler))
	http.HandleFunc("/api/winners", corsMiddleware(winnersHandler))
	http.HandleFunc("/api/rolling-number", corsMiddleware(rollingNumberHandler))
	http.HandleFunc("/api/start", corsMiddleware(startHandler))
	http.HandleFunc("/api/stop", corsMiddleware(stopHandler))

	// 启动服务器
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("🎉 年会抽奖系统启动成功!\n")
	fmt.Printf("📍 访问地址: http://localhost:%s\n", port)
	fmt.Printf("🔧 测试页面: http://localhost:%s/test\n", port)
	fmt.Printf("🎲 准备好开始抽奖了吗?\n\n")

	log.Fatal(http.ListenAndServe(":"+port, nil))
}
