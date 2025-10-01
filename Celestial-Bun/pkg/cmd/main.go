package cmd

import (
	"celestial-bun/pkg/http"
	"celestial-bun/pkg/invoker"
	"github.com/gotomicro/cetus/l"
	"github.com/gotomicro/ego"
	"github.com/gotomicro/ego/core/elog"
	egoserver "github.com/gotomicro/ego/server"
	"github.com/spf13/cobra"
	"os"
)

var RootCmd = &cobra.Command{
	Use:   "celestial-bun",
	Short: "celestial bun",
	Long:  "麦当的天机肉包，你的专属风水先生",
	Run: func(cmd *cobra.Command, args []string) {
		app := ego.New()
		invoker.Init()

		// append server
		server := make([]egoserver.Server, 0)
		server = append(server, http.ServerHttp())

		// 启动 HTTP Server
		err := app.Serve(server...).Run()
		if err != nil {
			elog.Panic("startup", l.E(err))
		}
	},
}

func Execute() {
	RootCmd.AddCommand(RootCmd)
	if err := RootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
