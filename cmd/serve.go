package cmd

import (
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/spf13/cobra"

	"project/internal/bootstrap"
	"project/internal/config"
	"project/internal/router"
)

var (
	port       string
	host       string
	configPath string
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "启动 API 服务器",
	Long:  `启动 HTTP 服务器并监听指定端口，处理 API 请求。`,
	Run: func(cmd *cobra.Command, args []string) {
		startServer()
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)

	serveCmd.Flags().StringVarP(&port, "port", "p", "8080", "服务器端口 (覆盖配置文件)")
	serveCmd.Flags().StringVar(&host, "host", "0.0.0.0", "服务器主机地址 (覆盖配置文件)")
	serveCmd.Flags().StringVar(&configPath, "config", "", "配置文件路径")
}

func startServer() {
	log.Println("Loading configuration...")
	cfg := config.Load(configPath)

	if len(port) != 0 {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.Server.Port = p
		} else {
			log.Fatalf("Invalid port number: %s", port)
		}
	}
	if len(host) != 0 {
		cfg.Server.Host = host
	}

	log.Printf("Configuration loaded: server=%s, database=%s, cache=%s",
		cfg.Server.GetServerAddr(), cfg.Use.Database, cfg.Use.Cache)

	log.Println("Initializing resources...")
	deps, err := bootstrap.Init(cfg)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	app := bootstrap.NewApp(cfg, deps.Logger)

	log.Println("Setting up routes...")
	routerDeps := &router.Dependencies{
		UserService: deps.UserService,
		ItemService: deps.ItemService,
		Metrics:     deps.Metrics,
	}
	router.NewRouter(app, routerDeps, cfg)

	addr := cfg.Server.GetServerAddr()
	log.Printf("Starting server on %s", addr)

	go func() {
		if err := app.Listen(addr); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	if err := app.Shutdown(); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	bootstrap.Close(cfg, deps.Logger)

	log.Println("Server exited")
}
