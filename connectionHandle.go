package main

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func handleConnection(app *tview.Application, conn ConnWrapper) {
	// Goroutine to receive messages
	go func() {
		scanner := bufio.NewScanner(conn.Conn)
		for scanner.Scan() {
			text := scanner.Text()
			app.QueueUpdateDraw(func() {
				fmt.Fprintf(messages, "[green]Peer:[white] %s\n", text)
			})
		}
	}()

	// InputField handler
	input.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			text := input.GetText()
			if strings.TrimSpace(text) != "" {
				fmt.Fprintf(messages, "[blue]You:[white] %s\n", text)
				fmt.Fprintln(conn.Conn, text)
				input.SetText("")
			}
		}
	})
}
