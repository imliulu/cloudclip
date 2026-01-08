package main

import (
	_ "cloudclip/internal/packed"

	_ "cloudclip/internal/logic"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"

	"github.com/gogf/gf/v2/os/gctx"

	"cloudclip/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
