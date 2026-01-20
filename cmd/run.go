package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"log"
	"v2ray-acme/acme"
)

// runCmd represents the run command
var runCmd = &cobra.Command{
	Use:   "run v2ray-core",
	Short: "Run V2Ray with config, the default command",
	Long:  "Run V2Ray with config, the default command.",
	RunE:  run,
}

// run v2ray-core 执行逻辑
func run(cmd *cobra.Command, args []string) error {
	log.Printf("V2Ray ACME v%s 启动中...", Version)

	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("配置加载失败: %w", err)
	}

	// 1. 创建证书管理器
	certManager := acme.NewManager(cfg)

	// 2. 创建并运行启动器
	launcher := NewLauncher(cfg, certManager)

	if err := launcher.Run(cmd.Context()); err != nil {
		return fmt.Errorf("启动失败: %w", err)
	}

	log.Println("V2Ray ACME 已退出")
	return nil
}

func init() {
	rootCmd.AddCommand(runCmd)
}
