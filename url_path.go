package easypost

import (
	"net/url"
	"strings"
)

// escapePathSegment encodes a caller-supplied value (usually an object ID) so
// it stays a single URL path segment: "/", "?", "#" and "%" are escaped.
// url.PathEscape leaves "." alone, so the dot segments "." and ".." (and the
// empty string) are rejected by checkPathSegments when the request is made.
func escapePathSegment(value string) string {
	return url.PathEscape(value)
}

// checkPathSegments rejects a request path with an empty, "." or ".." segment.
// Literal paths in this library never contain one, so such a segment can only
// come from a path parameter, and url.ResolveReference would otherwise resolve
// it into a different API resource.
func checkPathSegments(path string) error {
	for _, segment := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		if segment == "" || segment == "." || segment == ".." {
			return newInvalidParameterError("path " + path)
		}
	}
	return nil
}
