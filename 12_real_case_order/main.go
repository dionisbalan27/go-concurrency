package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Order struct {
	ID       int
	Menu     string
	Price    int
	Customer string
}

type ProcessResult struct {
	OrderID int
	Success bool
	Message string
}

type NotifResult struct {
	Type    string
	Message string
	Err     error
}

type StockManager struct {
	mu    sync.RWMutex
	stock map[string]int
}

func NewStockManager() *StockManager {
	return &StockManager{
		stock: map[string]int{
			"Nasi Goreng": 5,
			"Mie Ayam":    4,
			"Soto":        3,
		},
	}
}

func (s *StockManager) DecreaseStock(menu string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stock[menu] <= 0 {
		return false
	}
	s.stock[menu]--
	return true
}

func (s *StockManager) RollbackStock(menu string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stock[menu]++
}

func (s *StockManager) DisplayStock() {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for menu, count := range s.stock {
		fmt.Printf("    %-15s: %d servings\n", menu, count)
	}
}

func processPayment(order Order) error {
	time.Sleep(time.Duration(rand.Intn(150)+100) * time.Millisecond)

	if rand.Intn(10) < 3 {
		return fmt.Errorf("payment declined — insufficient balance")
	}
	return nil
}

func sendEmail(order Order, ch chan<- NotifResult) {
	time.Sleep(time.Duration(rand.Intn(100)+50) * time.Millisecond)
	ch <- NotifResult{
		Type:    "Email",
		Message: fmt.Sprintf("confirmation email → %s@mail.com", order.Customer),
	}
}

func sendPushNotif(order Order, ch chan<- NotifResult) {
	time.Sleep(time.Duration(rand.Intn(80)+30) * time.Millisecond)
	ch <- NotifResult{
		Type:    "Push",
		Message: fmt.Sprintf("push notification → phone %s", order.Customer),
	}
}

func updateHistory(order Order, ch chan<- NotifResult) {
	time.Sleep(time.Duration(rand.Intn(60)+20) * time.Millisecond)
	ch <- NotifResult{
		Type:    "History",
		Message: fmt.Sprintf("order history #%d saved", order.ID),
	}
}

func runNotifications(order Order) {
	ch := make(chan NotifResult, 3)

	go sendEmail(order, ch)
	go sendPushNotif(order, ch)
	go updateHistory(order, ch)

	for range 3 {
		result := <-ch
		if result.Err != nil {
			fmt.Printf("      [WARN] %s failed: %v\n", result.Type, result.Err)
		} else {
			fmt.Printf("      [%s] %s\n", result.Type, result.Message)
		}
	}
}

func processOrder(order Order, stock *StockManager) ProcessResult {
	prefix := fmt.Sprintf("Order #%d (%s - %s)", order.ID, order.Menu, order.Customer)

	if !stock.DecreaseStock(order.Menu) {
		return ProcessResult{
			OrderID: order.ID,
			Success: false,
			Message: fmt.Sprintf("%s → FAILED: out of stock", prefix),
		}
	}

	if err := processPayment(order); err != nil {
		stock.RollbackStock(order.Menu)
		return ProcessResult{
			OrderID: order.ID,
			Success: false,
			Message: fmt.Sprintf("%s → FAILED: %v (stock rolled back)", prefix, err),
		}
	}

	fmt.Printf("  ✓ %s → payment successful, sending notifications...\n", prefix)
	runNotifications(order)

	return ProcessResult{
		OrderID: order.ID,
		Success: true,
		Message: fmt.Sprintf("%s → DONE (Rp %s)", prefix, formatIDR(order.Price)),
	}
}

func tallyRevenue(ch <-chan int, done chan<- int) {
	total := 0
	for price := range ch {
		total += price
	}
	done <- total
}

func main() {
	fmt.Println("=== FOOD ORDER SYSTEM (v2 — with error handling) ===")
	fmt.Println()

	stock := NewStockManager()

	fmt.Println("Initial stock:")
	stock.DisplayStock()
	fmt.Println()

	orders := []Order{
		{1, "Nasi Goreng", 25000, "Budi"},
		{2, "Mie Ayam", 15000, "Ani"},
		{3, "Soto", 20000, "Citra"},
		{4, "Nasi Goreng", 25000, "Dodi"},
		{5, "Mie Ayam", 15000, "Eka"},
		{6, "Soto", 20000, "Fajar"},
		{7, "Nasi Goreng", 25000, "Gina"},
		{8, "Nasi Goreng", 25000, "Hani"},
		{9, "Soto", 20000, "Irwan"},
		{10, "Mie Ayam", 15000, "Joko"},
	}

	chRevenue := make(chan int, len(orders))
	chDone := make(chan int)
	go tallyRevenue(chRevenue, chDone)

	fmt.Printf("Processing %d orders concurrently...\n", len(orders))
	fmt.Println()

	var wg sync.WaitGroup
	start := time.Now()

	for _, order := range orders {
		wg.Add(1)
		go func(o Order) {
			defer wg.Done()
			result := processOrder(o, stock)
			if result.Success {
				chRevenue <- o.Price
			} else {
				fmt.Printf("  ✗ %s\n", result.Message)
			}
		}(order)
	}

	wg.Wait()
	close(chRevenue)
	total := <-chDone

	fmt.Println()
	fmt.Printf("Completed in: %v\n", time.Since(start))
	fmt.Println()
	fmt.Println("Final stock:")
	stock.DisplayStock()
	fmt.Println()
	fmt.Printf("Total revenue: Rp %s\n", formatIDR(total))
}

func formatIDR(amount int) string {
	s := fmt.Sprintf("%d", amount)
	result := ""
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result += "."
		}
		result += string(c)
	}
	return result
}
