// {{.project_name}} 服务入口：oekit bootstrap 组合根 + Hertz RunServer。
package main

import (
	"os"

	"{{.module_name}}/cmd/server/bootstrap"
)

func main() {
	if err := bootstrap.Run(); err != nil {
		os.Exit(1)
	}
}
