package main

import (
	"fmt"
	"io"
	"log"
	"math"
	"math/rand"

	"github.com/gliderlabs/ssh"
)

type Tunnel struct {
	w      io.Writer
	donech chan struct{}
}

var tunnels = map[int]chan Tunnel{}

func main() {
	ssh.Handle(func(s ssh.Session) {
		id := rand.Intn(math.MaxInt)
		tunnels[id] = make(chan Tunnel)

		fmt.Println("tunnel ID ->", id)

		tunnel := <-tunnels[id]
		fmt.Println("tunnel is ready")

		_, err := io.Copy(tunnel.w, s)
		if err != nil {
			log.Fatal(err)
		}
		close(tunnel.donech)
		s.Write([]byte("process completed"))
	})

	log.Fatal(ssh.ListenAndServe(":2222", nil))
}
