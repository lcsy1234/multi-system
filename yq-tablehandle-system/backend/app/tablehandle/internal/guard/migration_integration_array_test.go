//go:build integration

package guard

import "github.com/lib/pq"

func pqStringArray(items []string) interface{} {
	return pq.Array(items)
}
