package main

import (
	"bufio"
	"fmt"
	"math"
	"math/big"
	"os"
	"strings"
	"time"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	inputCh := make(chan string)

	go func() {
		for {
			input, err := reader.ReadString('\n')
			if err != nil {
				close(inputCh)
				return
			}
			inputCh <- strings.TrimSpace(strings.ToLower(input))
		}
	}()

	fmt.Println("======================================")
	fmt.Println("     Zeno Installer v1.0.0")
	fmt.Println("======================================")
	fmt.Println("This installer does not install anything.")
	fmt.Println("Type 'q' to quit.")
	fmt.Println()

	ticker := time.NewTicker(700 * time.Millisecond)
	defer ticker.Stop()

	step := 0
	firstRender := true

	for {
		select {
		case input, ok := <-inputCh:
			if !ok {
				fmt.Println("\nInput stream closed.")
				return
			}
			if input == "q" {
				fmt.Println()
				fmt.Println("Installation aborted by user.")
				fmt.Println("You stopped in the middle of an infinite approach.")
				fmt.Println("Completion kept getting closer, but never arrived.")
				return
			}

		case <-ticker.C:
			step++

			remaining := math.Pow(2, -float64(step))

			// progress文字列はbig.Floatで作る
			prec := uint(256)
			one := new(big.Float).SetPrec(prec).SetFloat64(1)
			two := new(big.Float).SetPrec(prec).SetFloat64(2)
			hundred := new(big.Float).SetPrec(prec).SetFloat64(100)

			remBig := new(big.Float).SetPrec(prec).SetFloat64(1)
			for i := 0; i < step; i++ {
				remBig.Quo(remBig, two)
			}

			progressBig := new(big.Float).SetPrec(prec)
			progressBig.Sub(one, remBig)
			progressBig.Mul(progressBig, hundred)

			progressText := progressBig.Text('f', 15) + "%"
			if progressText == "100.000000000000000%" {
				progressText = "99.999999999999999%"
			}

			msg := "Almost done..."
			if step < 3 {
				msg = "Initializing paradox installer..."
			} else if step < 5 {
				msg = "Checking environment..."
			} else if step < 8 {
				msg = "Installing core components..."
			} else if step < 12 {
				msg = "Applying configuration..."
			} else if step < 16 {
				msg = "Finalizing installation..."
			}

			barWidth := 30
			progressForBar, _ := progressBig.Float64()
			filled := int(progressForBar / 100.0 * float64(barWidth))
			if filled >= barWidth {
				filled = barWidth - 1
			}
			bar := strings.Repeat("#", filled) + strings.Repeat("-", barWidth-filled)

			if !firstRender {
				fmt.Print("\033[3A")
			}
			firstRender = false

			fmt.Print("\r\033[K")
			fmt.Println(msg)

			fmt.Print("\r\033[K")
			fmt.Printf("[%s] %s\n", bar, progressText)

			fmt.Print("\r\033[K")
			fmt.Printf("Approx. remaining: %.10e\n", remaining)
		}
	}
}
