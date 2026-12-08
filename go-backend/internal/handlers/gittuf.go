// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package handlers

import (
	"errors"
	"net/http"

	"github.com/gittuf/visualizer/go-backend/internal/logger"
	"github.com/gittuf/visualizer/go-backend/internal/models"
	"github.com/gittuf/visualizer/go-backend/internal/services"
	"github.com/gittuf/visualizer/go-backend/internal/validation"

	"github.com/gin-gonic/gin"
)

var defaultVerifyRefs = []string{"main"}

// Lists the current policy of a remote repo using gittuf
func GittufPolicy(c *gin.Context) {
	var req models.GittufPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c, err)
		return
	}
	if !requireFields(c, "url", req.URL) {
		return
	}

	repoPath, cleanup, ok := loadRemoteRepoForGittuf(c, req.URL, "/gittuf/policy")
	if !ok {
		return
	}
	defer cleanup()

	writePolicyOverview(c, repoPath, "/gittuf/policy")
}

// Lists the current policy of a local repo using gittuf
func GittufPolicyLocal(c *gin.Context) {
	var req models.GittufPolicyLocalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c, err)
		return
	}
	if !requireFields(c, "path", req.Path) {
		return
	}

	absPath, ok := validateLocalRepoPath(c, req.Path)
	if !ok {
		return
	}

	writePolicyOverview(c, absPath, "/gittuf/policy-local")
}

// Verifies refs of a remote repo against its gittuf policy
func GittufVerify(c *gin.Context) {
	var req models.GittufVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c, err)
		return
	}
	if !requireFields(c, "url", req.URL) {
		return
	}

	repoPath, cleanup, ok := loadRemoteRepoForGittuf(c, req.URL, "/gittuf/verify")
	if !ok {
		return
	}
	defer cleanup()

	writeVerifyResults(c, repoPath, req.Refs, req.LatestOnly, "/gittuf/verify")
}

// Verifies refs of a local repo against its gittuf policy
func GittufVerifyLocal(c *gin.Context) {
	var req models.GittufVerifyLocalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c, err)
		return
	}
	if !requireFields(c, "path", req.Path) {
		return
	}

	absPath, ok := validateLocalRepoPath(c, req.Path)
	if !ok {
		return
	}

	writeVerifyResults(c, absPath, req.Refs, req.LatestOnly, "/gittuf/verify-local")
}

func loadRemoteRepoForGittuf(c *gin.Context, url, endpoint string) (string, func(), bool) {
	if err := validation.ValidateRemoteURL(url); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: err.Error(),
			Code:  http.StatusBadRequest,
		})
		return "", nil, false
	}

	repoPath, cleanup, err := services.CloneForGittuf(url)
	if err != nil {
		logger.Sugar.Errorf("Exception in %s: %v", endpoint, err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to clone or fetch repository",
			Code:    http.StatusInternalServerError,
			Details: err.Error(),
		})
		return "", nil, false
	}

	return repoPath, cleanup, true
}

func writePolicyOverview(c *gin.Context, repoPath, endpoint string) {
	overview, err := services.GittufPolicyOverview(c.Request.Context(), repoPath)
	if err != nil {
		writeGittufError(c, endpoint, "Failed to load gittuf policy", err)
		return
	}

	c.JSON(http.StatusOK, overview)
}

func writeVerifyResults(c *gin.Context, repoPath string, refs []string, latestOnly bool, endpoint string) {
	if len(refs) == 0 {
		refs = defaultVerifyRefs
	}

	results, err := services.GittufVerifyRefs(c.Request.Context(), repoPath, refs, latestOnly)
	if err != nil {
		writeGittufError(c, endpoint, "Failed to verify refs", err)
		return
	}

	c.JSON(http.StatusOK, results)
}

// Not using gittuf is an expected answer for many repositories, so it is
// reported as 404 instead of a server error.
func writeGittufError(c *gin.Context, endpoint, action string, err error) {
	if errors.Is(err, services.ErrNotGittufRepo) {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: err.Error(),
			Code:  http.StatusNotFound,
		})
		return
	}

	logger.Sugar.Errorf("Exception in %s: %v", endpoint, err)
	c.JSON(http.StatusInternalServerError, models.ErrorResponse{
		Error:   action,
		Code:    http.StatusInternalServerError,
		Details: err.Error(),
	})
}
