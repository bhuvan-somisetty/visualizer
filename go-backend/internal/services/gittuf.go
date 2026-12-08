// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/gittuf/gittuf/experimental/gittuf"
	verifyopts "github.com/gittuf/gittuf/experimental/gittuf/options/verify"
	"github.com/gittuf/visualizer/go-backend/internal/logger"
	"github.com/gittuf/visualizer/go-backend/internal/models"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
)

const (
	gittufPolicyRef   = "policy"
	gittufTargetsRole = "targets"
	gittufRSLRef      = "refs/gittuf/reference-state-log"
)

// ErrNotGittufRepo is returned when a repository has no gittuf RSL, which
// means gittuf has not been set up for it.
var ErrNotGittufRepo = errors.New("this repository does not use gittuf yet (no refs/gittuf/reference-state-log)")

// The rule types returned by gittuf live in an internal package, so these
// local interfaces are used to read the optional parts of a global rule.
type thresholdRule interface{ GetThreshold() int }
type namespacedRule interface{ GetProtectedNamespaces() []string }

// cloneTimeout bounds how long cloning and fetching a repository may take, so a
// very large or slow repository can't hold a request open forever.
const cloneTimeout = 5 * time.Minute

// Clones a repository as a bare repository with all branches and gittuf refs,
// so that gittuf itself can read the policy and the RSL. When GITTUF_CACHE_DIR
// is set, the clone is kept there and later requests only fetch what is new.
// Returns the repository path and a cleanup function
func CloneForGittuf(url string) (string, func(), error) {
	ctx, cancel := context.WithTimeout(context.Background(), cloneTimeout)
	defer cancel()

	if baseDir := cloneCacheDir(); baseDir != "" {
		return cloneCached(ctx, baseDir, url)
	}

	tempDir, err := os.MkdirTemp("", "gittuf-viz-*")
	if err != nil {
		return "", nil, fmt.Errorf("failed to create temp directory: %w", err)
	}

	cleanup := func() {
		logger.Sugar.Infof("Cleaning up temp directory: %s", tempDir)
		os.RemoveAll(tempDir)
	}

	repo, err := git.PlainCloneContext(ctx, tempDir, true, &git.CloneOptions{URL: url})
	if err != nil {
		cleanup()
		return "", nil, fmt.Errorf("failed to clone repository: %w", err)
	}

	if err := fetchBranchesAndGittufRefs(ctx, repo); err != nil {
		cleanup()
		return "", nil, err
	}

	return tempDir, cleanup, nil
}

func fetchBranchesAndGittufRefs(ctx context.Context, repo *git.Repository) error {
	err := repo.FetchContext(ctx, &git.FetchOptions{
		RefSpecs: []config.RefSpec{
			"+refs/heads/*:refs/heads/*",
			"+refs/gittuf/*:refs/gittuf/*",
		},
	})
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return fmt.Errorf("failed to fetch branches and gittuf refs: %w", err)
	}

	return nil
}

// Uses gittuf to list the rules (including delegated rules), the principals
// trusted by the top-level rule file, and the global rules of the current
// policy.
func GittufPolicyOverview(ctx context.Context, repoPath string) (models.GittufPolicyOverview, error) {
	overview := models.GittufPolicyOverview{
		Rules:       []models.GittufRule{},
		Principals:  []models.GittufPrincipal{},
		GlobalRules: []models.GittufGlobalRule{},
	}

	tip := rslTip(repoPath)
	if cached, ok := cachedPolicy(tip); ok {
		return cached, nil
	}

	repo, err := loadGittufRepo(repoPath)
	if err != nil {
		return overview, err
	}

	rules, err := repo.ListRules(ctx, gittufPolicyRef)
	if err != nil {
		return overview, fmt.Errorf("failed to list rules: %w", err)
	}
	for _, rule := range rules {
		principalIDs := rule.Delegation.GetPrincipalIDs().Contents()
		sort.Strings(principalIDs)
		overview.Rules = append(overview.Rules, models.GittufRule{
			Name:       rule.Delegation.ID(),
			Depth:      rule.Depth,
			Namespaces: rule.Delegation.GetProtectedNamespaces(),
			Principals: principalIDs,
			Threshold:  rule.Delegation.GetThreshold(),
		})
	}

	principals, err := repo.ListPrincipals(ctx, gittufPolicyRef, gittufTargetsRole)
	if err != nil {
		return overview, fmt.Errorf("failed to list principals: %w", err)
	}
	for id, principal := range principals {
		overview.Principals = append(overview.Principals, models.GittufPrincipal{
			ID:       id,
			KeyCount: len(principal.Keys()),
			Metadata: principal.CustomMetadata(),
		})
	}
	sort.Slice(overview.Principals, func(i, j int) bool {
		return overview.Principals[i].ID < overview.Principals[j].ID
	})

	globalRules, err := repo.ListGlobalRules(ctx, gittufPolicyRef)
	if err != nil {
		return overview, fmt.Errorf("failed to list global rules: %w", err)
	}
	for _, globalRule := range globalRules {
		entry := models.GittufGlobalRule{Name: globalRule.GetName()}
		if rule, ok := globalRule.(thresholdRule); ok {
			entry.Threshold = rule.GetThreshold()
		}
		if rule, ok := globalRule.(namespacedRule); ok {
			entry.Namespaces = rule.GetProtectedNamespaces()
		}
		overview.GlobalRules = append(overview.GlobalRules, entry)
	}

	storePolicy(tip, overview)
	return overview, nil
}

// Runs gittuf verification for each ref and reports the result per ref
// instead of stopping at the first failure.
func GittufVerifyRefs(ctx context.Context, repoPath string, refs []string, latestOnly bool) ([]models.GittufVerifyResult, error) {
	repo, err := loadGittufRepo(repoPath)
	if err != nil {
		return nil, err
	}

	opts := []verifyopts.Option{}
	if latestOnly {
		opts = append(opts, verifyopts.WithLatestOnly())
	}

	tip := rslTip(repoPath)
	results := make([]models.GittufVerifyResult, 0, len(refs))
	for _, ref := range refs {
		target := refTarget(repoPath, ref)
		key := verifyCacheKey(tip, ref, target, latestOnly)
		canCache := tip != "" && target != ""
		if canCache {
			if cached, ok := cachedVerify(key); ok {
				results = append(results, cached)
				continue
			}
		}

		result := models.GittufVerifyResult{Ref: ref, Verified: true}
		if err := repo.VerifyRef(ctx, ref, opts...); err != nil {
			result.Verified = false
			result.Error = err.Error()
		}
		if canCache {
			verifyResults.Store(key, result)
		}
		results = append(results, result)
	}

	return results, nil
}

// Loads a repository with gittuf after checking that it has a gittuf RSL, so
// that callers get a clear error for repositories that do not use gittuf.
func loadGittufRepo(repoPath string) (*gittuf.Repository, error) {
	gitRepo, err := git.PlainOpen(repoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open repository: %w", err)
	}
	if _, err := gitRepo.Reference(gittufRSLRef, true); err != nil {
		return nil, ErrNotGittufRepo
	}

	repo, err := gittuf.LoadRepository(repoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load repository: %w", err)
	}

	return repo, nil
}
