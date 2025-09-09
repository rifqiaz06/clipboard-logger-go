package main

import (
	"fmt"
	"os"
	"time"

	"github.com/atotto/clipboard"
)

func main() {
	const logfile = "log.txt"
	var previousClipboard string = ""

	fmt.Println("Memulai monitoring clipboard..")
	fmt.Println("Tekan Ctrl+C untuk berhenti")

	for {
		currentClipboard, _ := clipboard.ReadAll()

		if currentClipboard != previousClipboard && currentClipboard != "" {
			fmt.Println("Clipboard Berubah")

			escapedContent := fmt.Sprintf("%q", currentClipboard)
			content := fmt.Sprintf("{%s} %s\n",time.Now().Format("2006-01-02 15:04:05"), escapedContent)

			err := saveToFile(logfile, content)
			if err != nil {
				fmt.Println("Gagal menyimpan content kedalam file:", err)
				os.Exit(1)
			}
			previousClipboard = currentClipboard
		}
		time.Sleep(500 * time.Millisecond) // 500 milidetik = 0.5 detik
	}
}

func saveToFile(filename, content string) error {
	file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(content)
	return err
}