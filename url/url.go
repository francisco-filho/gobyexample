package url

import (
	"fmt"
	"errors"
	"strings"
)

type URL struct {
	Scheme string
	Host string
	Path string
}

func Parse(urlstr string) (*URL, error){
	scheme, after, found := strings.Cut(urlstr, "://")

	if !found {
		return nil, errors.New("scheme absent")
	}

	host, path, _ := strings.Cut(after, "/")

	return &URL{
		Scheme: scheme,
		Host: host,
		Path: path,
	}, nil
}

func (u *URL) String() string {
	return fmt.Sprintf("%s://%s/%s", u.Scheme, u.Host, u.Path)
}
