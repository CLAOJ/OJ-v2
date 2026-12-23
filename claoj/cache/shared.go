package cache

import (
	"bytes"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

const (
	sharedPrefix = "shared:"
	// Must outlive every ttl passed to Shared, so no body from before a Forget
	// is left when the counter starts over.
	sharedVersionTTL = time.Hour
)

var sharedBuilds singleflight.Group

// Shared returns the response body cached in Redis under group and variant, or
// builds it once for all callers waiting on this process and keeps it for ttl.
// Only for bodies that are the same for every caller allowed to see them: check
// permissions first and put whatever else changes the body in variant.
// Without Redis it just builds.
func Shared(group, variant string, ttl time.Duration, build func() ([]byte, error)) ([]byte, error) {
	if Client == nil {
		return build()
	}
	key := sharedPrefix + group + ":" + variant
	// One round trip: a stored body starts with the version it was built for.
	version := "0"
	vals, err := Client.MGet(Ctx, sharedPrefix+group, key).Result()
	if err == nil {
		if v, ok := vals[0].(string); ok {
			version = v
		}
		if raw, ok := vals[1].(string); ok {
			if v, body, _ := bytes.Cut([]byte(raw), []byte("\n")); string(v) == version {
				return body, nil
			}
		}
	}
	body, err, _ := sharedBuilds.Do(key+"\n"+version, func() (any, error) {
		body, err := build()
		if err == nil {
			Client.Set(Ctx, key, append([]byte(version+"\n"), body...), ttl)
		}
		return body, err
	})
	if err != nil {
		return nil, err
	}
	return body.([]byte), nil
}

// Forget drops every variant of group, including one being built right now.
func Forget(group string) {
	if Client == nil {
		return
	}
	Client.TxPipelined(Ctx, func(p redis.Pipeliner) error {
		p.Incr(Ctx, sharedPrefix+group)
		p.Expire(Ctx, sharedPrefix+group, sharedVersionTTL)
		return nil
	})
}
