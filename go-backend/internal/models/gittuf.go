// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package models

type GittufPolicyRequest struct {
	URL string `json:"url"`
}

type GittufPolicyLocalRequest struct {
	Path string `json:"path"`
}

type GittufVerifyRequest struct {
	URL        string   `json:"url"`
	Refs       []string `json:"refs"`
	LatestOnly bool     `json:"latestOnly"`
}

type GittufVerifyLocalRequest struct {
	Path       string   `json:"path"`
	Refs       []string `json:"refs"`
	LatestOnly bool     `json:"latestOnly"`
}

type GittufRule struct {
	Name       string   `json:"name"`
	Depth      int      `json:"depth"`
	Namespaces []string `json:"namespaces"`
	Principals []string `json:"principals"`
	Threshold  int      `json:"threshold"`
}

type GittufPrincipal struct {
	ID       string            `json:"id"`
	KeyCount int               `json:"keyCount"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

type GittufGlobalRule struct {
	Name       string   `json:"name"`
	Threshold  int      `json:"threshold,omitempty"`
	Namespaces []string `json:"namespaces,omitempty"`
}

type GittufPolicyOverview struct {
	Rules       []GittufRule       `json:"rules"`
	Principals  []GittufPrincipal  `json:"principals"`
	GlobalRules []GittufGlobalRule `json:"globalRules"`
}

type GittufVerifyResult struct {
	Ref      string `json:"ref"`
	Verified bool   `json:"verified"`
	Error    string `json:"error,omitempty"`
}
