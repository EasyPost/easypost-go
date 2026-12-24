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

// pathSegmentNormalizer makes "%2e" and "\" compare as "." and "/", which is
// how some HTTP stacks treat them.
var pathSegmentNormalizer = strings.NewReplacer("%2e", ".", "%2E", ".", `\`, "/")

// checkPathSegments rejects a request path with an empty, "." or ".." segment.
// Literal paths in this library never contain one, so such a segment can only
// come from a path parameter, and url.ResolveReference would otherwise resolve
// it into a different API resource. The query string is not checked.
func checkPathSegments(path string) error {
	segments := path
	if end := strings.IndexAny(segments, "?#"); end >= 0 {
		segments = segments[:end]
	}
	segments = strings.TrimPrefix(pathSegmentNormalizer.Replace(segments), "/")
	for _, segment := range strings.Split(segments, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return newInvalidParameterError("path " + path)
		}
	}
	return nil
}
