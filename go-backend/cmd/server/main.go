// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"io/fs"
	"log"
	"os"
	"strings"

	"github.com/gittuf/visualizer/go-backend/internal/handlers"
	"github.com/gittuf/visualizer/go-backend/internal/logger"
	"github.com/gittuf/visualizer/go-backend/internal/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// A .env file is optional: hosted deployments set the environment directly.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("Error loading .env file: %v", err)
	}

	// Initialize zap logger
	logger.Initialize()
	defer logger.Sync()

	// Initialize Gin router
	router := gin.Default()

	// CORS configuration for React frontend
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{
		"http://localhost:3000",
		"http://localhost:5173",
	}
	// ALLOWED_ORIGINS adds the frontend's address for hosted deployments, as a
	// comma-separated list.
	for _, origin := range strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			config.AllowOrigins = append(config.AllowOrigins, origin)
		}
	}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	router.Use(cors.New(config))

	// health check endpoint
	router.GET("/health", handlers.Health)

	// Endpoints backed by the gittuf library
	router.POST("/gittuf/policy", handlers.GittufPolicy)
	router.POST("/gittuf/verify", handlers.GittufVerify)

	// A hosted instance (VISUALIZER_HOSTED=true) must not read folders on the
	// server, and only serves the gittuf endpoints above.
	if os.Getenv("VISUALIZER_HOSTED") != "true" {
		// Remote repository endpoints
		router.POST("/commits", handlers.ListCommits)
		router.POST("/metadata", handlers.GetMetadata)
		router.POST("/metadata-single", handlers.GetMetadataSingle)
		router.POST("/policy-query", handlers.QueryPolicyRemote)

		// Local repository endpoints
		router.POST("/commits-local", handlers.ListCommitsLocal)
		router.POST("/metadata-local", handlers.GetMetadataLocal)
		router.POST("/metadata-local-single", handlers.GetMetadataLocalSingle)
		router.POST("/policy-query-local", handlers.QueryPolicyLocal)
		router.POST("/gittuf/policy-local", handlers.GittufPolicyLocal)
		router.POST("/gittuf/verify-local", handlers.GittufVerifyLocal)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	services.WarmUp()

	if err := router.Run(":" + port); err != nil {
		logger.Sugar.Fatal(err)
	}
}
