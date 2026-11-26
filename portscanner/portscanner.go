package portscanner

import (
	"fmt"
	"net"
	"strconv"
	"sync"
	"time"
)

// methods to start port scanner
func Start(port int, url string, wg *sync.WaitGroup) {
	defer wg.Done()
	checkPort(url, port)
}

func checkPort(url string, port int) {
	fullUrl := url + ":" + strconv.Itoa(port)

	conn, err := net.DialTimeout("tcp", fullUrl, time.Second * 3)
	if err != nil {
		return
	}
	defer conn.Close()

	

	result := fmt.Sprintf("port %d open", port)
	fmt.Println(result)
}
