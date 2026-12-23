package rules

import (
	"net/url"
	"path"
	"strings"
)

// Origin is where a sheet is: beside the files of a directory, or at the
// address it was fetched from. The url of a declaration is read from there.
type Origin struct {
	dir     string
	address *url.URL
}

// InDirectory is the origin of a sheet read from a file of the directory dir.
func InDirectory(dir string) *Origin { return &Origin{dir: dir} }

// AtAddress is the origin of a sheet fetched from address.
func AtAddress(address *url.URL) *Origin { return &Origin{address: address} }

// Address is the address the sheet was fetched from, "" for a file's and for
// no origin.
func (o *Origin) Address() string {
	if o == nil || o.address == nil {
		return ""
	}

	return o.address.String()
}

// Resolve is the url src of a sheet at o as the Document's images are named: as
// written when it has a scheme (ember:, data:, https:), from the sheet's address
// when it has one, in its directory otherwise.
func (o *Origin) Resolve(src string) string {
	switch {
	case src == "" || o == nil || strings.Contains(src, ":"):
		return src
	case o.address != nil:
		at, err := o.address.Parse(src)
		if err != nil {
			return src
		}
		return at.String()
	case o.dir == "":
		return src
	}

	return path.Join(o.dir, src)
}
