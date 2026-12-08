// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package validation

import (
	"errors"
	"testing"
)

func TestValidateRemoteURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		url          string
		allowedHosts string
		wantErr      bool
	}{
		{name: "allows everything when no hosts are set", url: "http://example.com/repo", allowedHosts: ""},
		{name: "accepts an allowed host", url: "https://github.com/gittuf/gittuf", allowedHosts: "github.com"},
		{name: "matches hosts case-insensitively", url: "https://GitHub.com/gittuf/gittuf", allowedHosts: " github.com , gitlab.com"},
		{name: "rejects another host", url: "https://example.com/repo", allowedHosts: "github.com", wantErr: true},
		{name: "rejects plain http", url: "http://github.com/gittuf/gittuf", allowedHosts: "github.com", wantErr: true},
		{name: "rejects ssh urls", url: "ssh://git@github.com/gittuf/gittuf", allowedHosts: "github.com", wantErr: true},
		{name: "rejects credentials in the url", url: "https://user:pass@github.com/gittuf/gittuf", allowedHosts: "github.com", wantErr: true},
		{name: "rejects a custom port", url: "https://github.com:8443/gittuf/gittuf", allowedHosts: "github.com", wantErr: true},
		{name: "rejects a look-alike host", url: "https://github.com.evil.test/repo", allowedHosts: "github.com", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validateRemoteURL(tt.url, tt.allowedHosts)
			if tt.wantErr && !errors.Is(err, ErrRemoteHostNotAllowed) {
				t.Fatalf("expected ErrRemoteHostNotAllowed, got %v", err)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}
