package main

import (
	"context"
	"log"

	"github.com/joaofilippe/driploop-club-api/internal/application"
	"github.com/joaofilippe/driploop-club-api/internal/config"
	"github.com/joaofilippe/driploop-club-api/internal/infra/database"
	"github.com/joaofilippe/driploop-club-api/internal/infra/server"
	"github.com/joaofilippe/driploop-club-api/internal/application/web"
	"github.com/spf13/cobra"
)

var applicationCmd = &cobra.Command{
	Use:   "application",
	Short: "Start the Drip Loop application",
	Run: func(cmd *cobra.Command, args []string) {
		startApplication()
	},
}

func init() {
	rootCmd.AddCommand(applicationCmd)
}

func startApplication() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	ctx := context.Background()
	if err := database.EnsureDatabase(ctx, cfg.DatabaseURL); err != nil {
		log.Fatalf("Could not ensure database exists: %v", err)
	}

	dbConnection, err := database.NewConnection(ctx, cfg.DatabaseDriver, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}
	defer dbConnection.Close()

	app := application.New(dbConnection)
	if err := app.Init(ctx, cfg); err != nil {
		log.Fatalf("Could not initialize application: %v", err)
	}

	h := web.NewHandlers(app)
	srv := server.NewServer(h, app.TenantManager, []byte(cfg.JWTSecret), cfg.IsDevelopment())

	log.Fatal(srv.Start(cfg.Port))
}
