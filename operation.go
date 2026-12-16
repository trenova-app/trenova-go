package trenova

import (
	"net/url"
	"strings"
)

type operation struct {
	method string
	path   string
	ids    []string
	query  url.Values
	body   func() ([]byte, error)
	keyed  bool
	key    string
}

func (o operation) url(base string) (string, error) {
	path := o.path
	for _, id := range o.ids {
		if id == "" || id == "." || id == ".." {
			return "", errPath
		}
		path = strings.Replace(path, "{}", url.PathEscape(id), 1)
	}
	if len(o.query) > 0 {
		path += "?" + o.query.Encode()
	}
	return base + path, nil
}

// Ptr supplies optional values including false, zero and empty strings.
func Ptr[T any](v T) *T { return &v }
