// Package signuporigin remembers which app sent a visitor here, from links
// like /?from=bulto&at=inicio, until they sign up.
package signuporigin

import (
	"regexp"

	"go.laravel.com/web"
)

const (
	sourceKey    = "signup_source"
	placementKey = "signup_placement"
)

var label = regexp.MustCompile(`^[a-z0-9_-]{1,64}$`)

func Remember(r *web.Request) {
	from := r.URL.Query().Get("from")
	if !label.MatchString(from) {
		return
	}
	r.Session().Put(sourceKey, from)
	r.Session().Forget(placementKey)
	if at := r.URL.Query().Get("at"); label.MatchString(at) {
		r.Session().Put(placementKey, at)
	}
}

// Of is the app this visitor came from and the spot in it that held the link.
// Each is nil when unknown.
func Of(r *web.Request) (source, placement *string) {
	remembered := func(key string) *string {
		if value, ok := r.Session().Value[string](key); ok {
			return &value
		}
		return nil
	}
	return remembered(sourceKey), remembered(placementKey)
}
