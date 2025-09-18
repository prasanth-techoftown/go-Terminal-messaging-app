# Terminal Chat App

A terminal-based peer-to-peer chat application in Go with a "hacker-style" interface. Communicate with users on the same network via TCP.

## Features
- Real-time messaging between two computers
- Hacker-style terminal UI with green-on-black theme
- Simple TCP client-server architecture
- Automatic IP scanning on local network

## Installation
Make sure you have Go installed.

```bash
# Clone the repository
git clone https://github.com/YOUR_USERNAME/go-Terminal-messaging-app.git
cd go-Terminal-messaging-app

Step 1: clone The repo
Step 2: Open the terminal with the location of Your cloned Repo
Step 3: Paste below Bulid code based on your Os

# Build for Windows OS
GOOS=windows GOARCH=amd64 go build -o tcp_chat.exe *.go

# Build for Linux OS
GOOS=linux GOARCH=amd64 go build -o tcp_chat *.go

