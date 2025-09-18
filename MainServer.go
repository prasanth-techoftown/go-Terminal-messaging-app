package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var messages *tview.TextView
var input *tview.InputField

func main() {
	app := tview.NewApplication()

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter chat name: ")
	chatName, _ := reader.ReadString('\n')
	chatName = strings.TrimSpace(chatName)

	// TextView for chat messages
	messages = tview.NewTextView().
		SetDynamicColors(true).
		SetRegions(true).
		SetScrollable(true)
	messages.SetBorder(true).
		SetTitle(fmt.Sprintf("[green]%s Chat 🤫ushh", chatName)).
		SetBackgroundColor(tcell.ColorBlack)

	// InputField for typing messages
	input = tview.NewInputField().
		SetLabel(fmt.Sprintf("[green]%s Chat[Enter the 🤫 ushh Message]", chatName)).
		SetFieldBackgroundColor(tcell.ColorBlack).
		SetFieldTextColor(tcell.ColorGreen)

	// Layout: messages above, input below
	flex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(messages, 0, 1, false).
		AddItem(input, 1, 0, true)

	// Ask user mode
	reader = bufio.NewReader(os.Stdin)
	fmt.Print("Connect to another user if Yes otherwise no to receive? (yes/no): ")
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(answer)

	var conn ConnWrapper
	if answer == "yes" {
		ScannerIp()
		fmt.Print("Enter target IP: ")
		ip, _ := reader.ReadString('\n')
		ip = strings.TrimSpace(ip)
		fmt.Print("Enter target port: ")
		port, _ := reader.ReadString('\n')
		port = strings.TrimSpace(port)

		c, err := StartClient(ip, port)
		if err != nil {
			fmt.Println("Error connecting:", err)
			os.Exit(1)
		}
		conn = c
	} else {
		fmt.Print("Enter port to listen: ")
		port, _ := reader.ReadString('\n')
		port = strings.TrimSpace(port)

		c, err := StartServer(port)
		if err != nil {
			fmt.Println("Error starting server:", err)
			os.Exit(1)
		}
		conn = c
	}

	// Setup connection handler
	handleConnection(app, conn)

	if err := app.SetRoot(flex, true).EnableMouse(true).Run(); err != nil {
		panic(err)
	}
}
