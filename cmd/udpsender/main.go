package main
import (
	"net"
	"fmt"
	"bufio"
	"os"
)

func main() {
	raddr, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		fmt.Printf("udp resolve failed: %v\n", err)
	}
	conn, err := net.DialUDP("udp", nil, raddr)
	if err != nil {
		fmt.Printf("udp dial failed: %v\n", err)
	}
	defer conn.Close()
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print(">")
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("read input error: %v\n", err)
			return
		}
		conn.Write([]byte(input))
	}
}