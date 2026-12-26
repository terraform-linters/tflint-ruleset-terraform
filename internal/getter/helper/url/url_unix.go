// Copyright IBM Corp. 2015, 2025
// SPDX-License-Identifier: MPL-2.0

// Copied from go-getter v1.8.10. Unmodified, except for this comment.
// https://github.com/hashicorp/go-getter/blob/f37b03d00908f80dd071ca98bc348fd2f4711852/helper/url/url_unix.go

//go:build !windows

package url

import (
	"net/url"
)

func parse(rawURL string) (*url.URL, error) {
	return url.Parse(rawURL)
}
