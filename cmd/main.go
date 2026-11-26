package main

import (
	"fmt"
	"net"
	"os"
	"sync"

	ps "github.com/Samswrld02/port-scanner/portscanner"
)

func main() {

	if (len(os.Args) < 2) {
		println("give url please")
		os.Exit(-1)
	}
	
	fmt.Println("hello world")

	wg := sync.WaitGroup{}

	ip, err := net.LookupIP(os.Args[1]);
	if err != nil {
		fmt.Println("Error: ", err.Error())
		os.Exit(-1);
	}

	var ip4 net.IP = nil

	// ip4 address
	for i := range ip {
		if ip[i].To4() != nil {
			ip4 = ip[i]
			break
		}
	}
	

	fmt.Println(ip4)

	if ip4 == nil  {
		os.Exit(-1)
	}


	for i := range 65000 {
		wg.Add(1)
		go ps.Start(i,ip4.String() , &wg)
	}

	wg.Wait()

	fmt.Println("All ports scanned.")
}
