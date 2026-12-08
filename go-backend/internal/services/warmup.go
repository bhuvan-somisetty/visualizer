// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package services

import (
	"context"
	"os"
	"strings"

	"github.com/gittuf/visualizer/go-backend/internal/logger"
)

// WarmUp loads the repositories listed in WARM_REPOS (comma-separated URLs)
// in the background, so the first visitor of a hosted instance doesn't wait
// for the clone and the first policy and verify runs.
func WarmUp() {
	for _, url := range strings.Split(os.Getenv("WARM_REPOS"), ",") {
		url = strings.TrimSpace(url)
		if url == "" {
			continue
		}

		go func(url string) {
			repoPath, cleanup, err := CloneForGittuf(url)
			if err != nil {
				logger.Sugar.Warnf("Warm-up of %s failed: %v", url, err)
				return
			}
			defer cleanup()

			ctx := context.Background()
			if _, err := GittufPolicyOverview(ctx, repoPath); err != nil {
				logger.Sugar.Warnf("Warm-up policy of %s failed: %v", url, err)
				return
			}
			if _, err := GittufVerifyRefs(ctx, repoPath, []string{"main"}, true); err != nil {
				logger.Sugar.Warnf("Warm-up verify of %s failed: %v", url, err)
				return
			}
			logger.Sugar.Infof("Warm-up of %s done", url)
		}(url)
	}
}
