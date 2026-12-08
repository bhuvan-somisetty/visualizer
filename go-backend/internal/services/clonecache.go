// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/gittuf/visualizer/go-backend/internal/logger"
	"github.com/go-git/go-git/v5"
)

// cacheLocks holds one lock per repository URL, so two requests for the same
// repository never fetch into the same cached clone at the same time.
var cacheLocks sync.Map

// cloneCacheDir returns the folder for cached clones, set with
// GITTUF_CACHE_DIR. When it is empty, every request clones into a new
// temporary folder instead.
func cloneCacheDir() string {
	return strings.TrimSpace(os.Getenv("GITTUF_CACHE_DIR"))
}

func cachedClonePath(baseDir, url string) string {
	sum := sha256.Sum256([]byte(url))
	return filepath.Join(baseDir, hex.EncodeToString(sum[:16]))
}

func lockForURL(url string) *sync.Mutex {
	lock, _ := cacheLocks.LoadOrStore(url, &sync.Mutex{})
	return lock.(*sync.Mutex)
}

// cloneCached reuses a bare clone kept in baseDir and only fetches what is new.
// The returned release function must be called once the caller is done
// reading the repository.
func cloneCached(ctx context.Context, baseDir, url string) (string, func(), error) {
	lock := lockForURL(url)
	lock.Lock()

	repoPath := cachedClonePath(baseDir, url)
	repo, err := git.PlainOpen(repoPath)
	if err != nil {
		logger.Sugar.Infof("No cached clone for %s, cloning into %s", url, repoPath)
		if err := os.RemoveAll(repoPath); err != nil {
			lock.Unlock()
			return "", nil, fmt.Errorf("failed to clear cache folder: %w", err)
		}

		repo, err = git.PlainCloneContext(ctx, repoPath, true, &git.CloneOptions{URL: url})
		if err != nil {
			os.RemoveAll(repoPath)
			lock.Unlock()
			return "", nil, fmt.Errorf("failed to clone repository: %w", err)
		}
	}

	if err := fetchBranchesAndGittufRefs(ctx, repo); err != nil {
		lock.Unlock()
		return "", nil, err
	}

	return repoPath, lock.Unlock, nil
}
