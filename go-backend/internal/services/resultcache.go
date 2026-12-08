// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package services

import (
	"strings"
	"sync"

	"github.com/gittuf/visualizer/go-backend/internal/models"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

// Results are cached by the RSL tip: every policy change and every recorded ref
// update adds an RSL entry, so a new tip means the result has to be computed
// again. Verify results are also keyed by the ref's current target.
var (
	policyResults sync.Map // RSL tip -> models.GittufPolicyOverview
	verifyResults sync.Map // RSL tip, ref, target, latestOnly -> models.GittufVerifyResult
)

// rslTip returns the hash of the latest RSL entry, or "" if it can't be read,
// in which case nothing is cached.
func rslTip(repoPath string) string {
	repo, err := git.PlainOpen(repoPath)
	if err != nil {
		return ""
	}

	ref, err := repo.Reference(gittufRSLRef, true)
	if err != nil {
		return ""
	}

	return ref.Hash().String()
}

// refTarget returns the commit a ref points to, trying it as a branch name
// first, or "" if it can't be resolved.
func refTarget(repoPath, refName string) string {
	repo, err := git.PlainOpen(repoPath)
	if err != nil {
		return ""
	}

	candidates := []string{refName}
	if !strings.HasPrefix(refName, "refs/") {
		candidates = []string{"refs/heads/" + refName, refName}
	}

	for _, candidate := range candidates {
		if ref, err := repo.Reference(plumbing.ReferenceName(candidate), true); err == nil {
			return ref.Hash().String()
		}
	}

	return ""
}

func verifyCacheKey(tip, refName, target string, latestOnly bool) string {
	mode := "full"
	if latestOnly {
		mode = "latest"
	}
	return strings.Join([]string{tip, refName, target, mode}, "|")
}

func cachedPolicy(tip string) (models.GittufPolicyOverview, bool) {
	if tip == "" {
		return models.GittufPolicyOverview{}, false
	}
	value, ok := policyResults.Load(tip)
	if !ok {
		return models.GittufPolicyOverview{}, false
	}
	return value.(models.GittufPolicyOverview), true
}

func storePolicy(tip string, overview models.GittufPolicyOverview) {
	if tip != "" {
		policyResults.Store(tip, overview)
	}
}

func cachedVerify(key string) (models.GittufVerifyResult, bool) {
	value, ok := verifyResults.Load(key)
	if !ok {
		return models.GittufVerifyResult{}, false
	}
	return value.(models.GittufVerifyResult), true
}
