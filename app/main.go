package main

import (
	"fmt"
	"net"
	"os"
)

var _ = net.Listen
var _ = os.Exit

func main() {
	
	fmt.Println("Logs from your program will appear here!")
}