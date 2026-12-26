// Copyright IBM Corp. 2015, 2025
// SPDX-License-Identifier: MPL-2.0

// Copied from go-getter v1.8.10. Modified, see the CHANGED comments.
// https://github.com/hashicorp/go-getter/blob/f37b03d00908f80dd071ca98bc348fd2f4711852/source.go

package getter

// CHANGED: Removed the "fmt" and "path/filepath" imports used only by SubdirGlob.
import (
	"strings"
)

// CHANGED: Reformatted the examples below with gofmt.

// SourceDirSubdir takes a source URL and returns a tuple of the URL without
// the subdir and the subdir.
//
// ex:
//
//	dom.com/path/?q=p               => dom.com/path/?q=p, ""
//	proto://dom.com/path//*?q=p     => proto://dom.com/path?q=p, "*"
//	proto://dom.com/path//path2?q=p => proto://dom.com/path?q=p, "path2"
func SourceDirSubdir(src string) (string, string) {

	// URL might contains another url in query parameters
	stop := len(src)
	if idx := strings.Index(src, "?"); idx > -1 {
		stop = idx
	}

	// Calculate an offset to avoid accidentally marking the scheme
	// as the dir.
	var offset int
	if idx := strings.Index(src[:stop], "://"); idx > -1 {
		offset = idx + 3
	}

	// First see if we even have an explicit subdir
	idx := strings.Index(src[offset:stop], "//")
	if idx == -1 {
		return src, ""
	}

	idx += offset
	subdir := src[idx+2:]
	src = src[:idx]

	// Next, check if we have query parameters and push them onto the
	// URL.
	if idx = strings.Index(subdir, "?"); idx > -1 {
		query := subdir[idx:]
		subdir = subdir[:idx]
		src += query
	}

	return src, subdir
}

// CHANGED: Removed the SubdirGlob function, which is not used for detection.
