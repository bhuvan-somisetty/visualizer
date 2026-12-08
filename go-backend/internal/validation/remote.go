// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package validation

import (
	"errors"
	"net/url"
	"os"
	"strings"
)

var ErrRemoteHostNotAllowed = errors.New("only https repositories on the allowed hosts can be loaded")

// ValidateRemoteURL checks a repository URL against ALLOWED_REMOTE_HOSTS, a
// comma-separated list of host names such as "github.com". When the variable is
// empty every URL is allowed, so local development works as before.
func ValidateRemoteURL(rawURL string) error {
	return validateRemoteURL(rawURL, os.Getenv("ALLOWED_REMOTE_HOSTS"))
}

func validateRemoteURL(rawURL, allowedHosts string) error {
	if strings.TrimSpace(allowedHosts) == "" {
		return nil
	}

	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Scheme != "https" || parsed.User != nil || parsed.Port() != "" {
		return ErrRemoteHostNotAllowed
	}

	host := strings.ToLower(parsed.Hostname())
	for _, allowed := range strings.Split(allowedHosts, ",") {
		if host == strings.ToLower(strings.TrimSpace(allowed)) {
			return nil
		}
	}

	return ErrRemoteHostNotAllowed
}
