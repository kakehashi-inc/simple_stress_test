package progress

import (
	"fmt"
	"strings"
	"sync"
)

type Progress struct {
	completed int
	total     int
	mu        sync.Mutex
}

func New(total int) *Progress {
	return &Progress{
		total: total,
	}
}

func (p *Progress) Increment() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.completed++
	p.Display()
}

func (p *Progress) Display() {
	width := 50 // プログレスバーの幅
	filled := int(float64(width) * float64(p.completed) / float64(p.total))

	// プログレスバーの作成
	bar := strings.Repeat("=", filled)
	if filled < width {
		bar += ">"
		bar += strings.Repeat(" ", width-filled-1)
	}

	// 行をクリアして新しい表示を出力
	fmt.Printf("\033[2K\r[%s] %d/%d", bar, p.completed, p.total)
}
