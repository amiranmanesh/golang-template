package cmd

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"template/app"
	"time"

	"template/config"
	"template/pkg/lifecycle"
	"template/pkg/logger"
	"template/pkg/startupbanner"

	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Run the Template service",
	Long:  "Initialize and start all Template service components with graceful shutdown support.",
	Run:   serveRun,
}

func init() {
	rootCmd.AddCommand(serveCmd)
	serveCmd.PersistentFlags().StringVar(&cfgFile, "conf", "./config/config.local.toml", "The path to the configuration file")
}

func serveRun(_ *cobra.Command, _ []string) {
	printStartupBanner()

	// ---- 1️⃣ Load Config ----
	configPath := cfgFile
	if configPath == "" {
		configPath = "./config/config.local.toml"
	}

	if err := config.ParseConfig(configPath, &config.Cfg); err != nil {
		log.Fatalf("❌ Failed to load config: %v", err)
	}

	log.Printf("✅ Config loaded from: %s", configPath)
	log.Printf("   Version: %s | Production: %v", config.Cfg.Version, config.Cfg.Production)

	// ---- 2️⃣ Init Logger ----
	err := logger.InitLogger(config.Cfg.CastToLoggerConfig())
	if err != nil {
		log.Fatalf("❌ Failed to initialize logger: %v", err)
	}

	// ---- 3️⃣ Root context + JobGroup (Unified lifecycle) ----
	jobGroup := lifecycle.NewJobGroup(app.GetAppContext().BaseCtx)

	// Main service context
	ctx := jobGroup.Context()

	logger.Info(ctx, "🚀 Starting Template Service...")
	logger.Info(ctx, fmt.Sprintf("   REST Server: %s:%d", config.Cfg.Server.Rest.Host, config.Cfg.Server.Rest.Port))
	logger.Info(ctx, fmt.Sprintf("   gRPC Server: %s:%d", config.Cfg.Server.Grpc.Host, config.Cfg.Server.Grpc.Port))

	// ---- 4️⃣ Setup OS signal handling ----
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-stop
		logger.Info(ctx, "\n🛑 Shutdown signal received...")
		jobGroup.Cancel()
	}()

	// ---- 5️⃣ Initialize Infrastructure ----
	// TODO: Initialize your repositories, use cases, and adapters here
	// Example:
	// repoShutdown, repo := repository.New(config.Cfg)
	// us := usecase.New(config.Cfg, repo, jobGroup)
	// serverAdapter := adapter.New(config.Cfg, us)

	// ---- 6️⃣ Initialize Servers ----
	// TODO: Initialize your HTTP and gRPC servers here
	// Example:
	// httpShutdown, err := serverAdapter.HttpAdapter.InitServer()
	// if err != nil {
	//     log.Fatal(fmt.Errorf("failed to start HTTP server: %w", err))
	// }
	// grpcShutdown, err := serverAdapter.GrpcAdapter.InitServer()
	// if err != nil {
	//     log.Fatal(fmt.Errorf("failed to start gRPC server: %w", err))
	// }

	// ---- 7️⃣ Start background jobs ----
	// TODO: Add your background jobs/schedulers here
	// Example using gocron:
	// s := gocron.NewScheduler(time.UTC)
	// _, _ = s.Every(5).Minutes().Do(someBackgroundJob)
	// s.StartAsync()

	// Print startup banner
	bannerConfig := &startupbanner.SimpleConfig{
		AppName:     "Template Service",
		Version:     config.Cfg.Version,
		Environment: map[bool]string{true: "production", false: "development"}[config.Cfg.Production],
		Port:        fmt.Sprintf("%d", config.Cfg.Server.Rest.Port),
	}
	startupbanner.Print(bannerConfig)

	logger.Info(ctx, "✅ All services started successfully")
	logger.Info(ctx, "⏳ Waiting for shutdown signal...")

	// ---- 8️⃣ Wait for cancel ----
	<-ctx.Done()
	logger.Info(ctx, "🔻 Service shutting down gracefully...")

	// Shutdown context with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()

	// ---- 9️⃣ Graceful server shutdown ----
	// TODO: Shutdown your servers here
	// Example:
	// if err := httpShutdown(shutdownCtx); err != nil {
	//     logger.Error(ctx, fmt.Errorf("HTTP shutdown failed: %w", err))
	// }
	// if err := grpcShutdown(shutdownCtx); err != nil {
	//     logger.Error(ctx, fmt.Errorf("gRPC shutdown failed: %w", err))
	// }

	// ---- 🔟 Wait for all background jobs ----
	if err := jobGroup.Wait(shutdownCtx); err != nil {
		logger.Error(ctx, fmt.Errorf("wait for background jobs failed: %w", err))
	}

	// ---- 1️⃣1️⃣ Shutdown repository connections ----
	// TODO: Shutdown database connections and other resources
	// Example:
	// if err := repoShutdown(shutdownCtx); err != nil {
	//     logger.Error(ctx, fmt.Errorf("repository shutdown failed: %w", err))
	// }

	logger.Info(ctx, "✅ All services stopped gracefully.")
}

func printStartupBanner() {
	banner := `
╔═══════════════════════════════════════════════════════╗
║                                                       ║
║   ████████╗███████╗███╗   ███╗██████╗ ██╗      █████╗ ║
║   ╚══██╔══╝██╔════╝████╗ ████║██╔══██╗██║     ██╔══██╗║
║      ██║   █████╗  ██╔████╔██║██████╔╝██║     ███████║║
║      ██║   ██╔══╝  ██║╚██╔╝██║██╔═══╝ ██║     ██╔══██║║
║      ██║   ███████╗██║ ╚═╝ ██║██║     ███████╗██║  ██║║
║      ╚═╝   ╚══════╝╚═╝     ╚═╝╚═╝     ╚══════╝╚═╝  ╚═╝║
║                                                       ║
║           🚀 Template Service Starting...            ║
║                                                       ║
╚═══════════════════════════════════════════════════════╝
`
	fmt.Println(banner)
}
