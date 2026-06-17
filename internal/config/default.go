package config

import (
	"fmt"
	"octovpn/internal/layers/router"
)

func PrintDefaultTcpClientConfig() {
	fmt.Println()
	PrintRouterConfig(router.DefaultRouterTcpClientConfig())
	fmt.Println()

}

func PrintDefaultTcpListenConfig() {
	fmt.Println()
	PrintRouterConfig(router.DefaultRouterTcpListenConfig())
	fmt.Println()
}
