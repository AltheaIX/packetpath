package interceptor

import (
	"errors"
	"log"
	"packetpath/internal/config"

	"github.com/one-api/godivert"
	"golang.org/x/sys/windows"
)

func StartInterceptor(cfg config.Config) {
	socketHandle, err := godivert.New(
		"tcp",
		godivert.LayerSocket,
		0,
		godivert.FlagSniff|godivert.FlagRecvOnly,
	)

	if err != nil {
		if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			log.Fatal("Please run the program as administrator.")
			return
		}
		log.Fatal(err)
	}

	defer socketHandle.Close()

	packet := make([]byte, 1)
	var addr godivert.Address

	for {
		_, err := socketHandle.Recv(packet, &addr)
		if err != nil {
			log.Printf("Socket Recv error: %v", err)
			return
		}

		sockData := addr.Socket()
		if sockData == nil {
			return
		}

		intercept(sockData, cfg.ProgramName)
	}
}
