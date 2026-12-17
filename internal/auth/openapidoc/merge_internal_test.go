package openapidoc

import (
	"fmt"
	"slices"
	"strconv"
	"testing"
)

// quadraticMerge is the merge this package used before mergeParams kept an index: a scan of the accumulated list
// for every added parameter. The oracle below holds the indexed merge to its exact output.
func quadraticMerge(shared, own []DocParam) []DocParam {
	out := slices.Clone(shared)
	for _, p := range own {
		i := slices.IndexFunc(out, func(q DocParam) bool { return q.Name == p.Name && q.In == p.In })
		if i < 0 {
			out = append(out, p)
			continue
		}
		out[i] = p
	}
	return out
}

func TestMergeParams_MatchesTheQuadraticMerge(t *testing.T) {
	t.Parallel()
	q := func(name, in, typ string) DocParam { return DocParam{Name: name, In: in, Type: typ} }
	cases := map[string]struct{ shared, own []DocParam }{
		"empty":       {},
		"shared only": {shared: []DocParam{q("a", "query", "string"), q("b", "path", "string")}},
		"own only":    {own: []DocParam{q("a", "query", "string"), q("b", "path", "string")}},
		"override keeps the shared position": {
			shared: []DocParam{q("a", "query", "string"), q("b", "query", "string")},
			own:    []DocParam{q("b", "query", "integer"), q("c", "query", "string"), q("a", "query", "boolean")},
		},
		"same name in another location is a new parameter": {
			shared: []DocParam{q("a", "query", "string")},
			own:    []DocParam{q("a", "header", "string")},
		},
		"a duplicate own parameter replaces the appended one": {
			shared: []DocParam{q("a", "query", "string")},
			own:    []DocParam{q("b", "query", "string"), q("c", "query", "string"), q("b", "query", "integer")},
		},
		"a duplicate shared parameter is replaced at its first position": {
			shared: []DocParam{q("a", "query", "string"), q("x", "path", "string"), q("a", "query", "number")},
			own:    []DocParam{q("a", "query", "integer")},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, want := mergeParams(c.shared, c.own), quadraticMerge(c.shared, c.own)
			if !slices.Equal(got, want) {
				t.Errorf("mergeParams = %+v, want %+v", got, want)
			}
		})
	}
}

func TestMergeParams_DoesNotModifyShared(t *testing.T) {
	t.Parallel()
	shared := []DocParam{{Name: "a", In: "query", Type: "string"}}
	mergeParams(shared, []DocParam{{Name: "a", In: "query", Type: "integer"}})
	if shared[0].Type != "string" {
		t.Errorf("shared = %+v", shared)
	}
}

// wideParams returns n parameters on the path item and n on the operation, every other one overriding its path
// counterpart, so the merge does both its replace and its append work.
func wideParams(n int) ([]DocParam, []DocParam) {
	shared := make([]DocParam, n)
	own := make([]DocParam, n)
	for i := range n {
		shared[i] = DocParam{Name: fmt.Sprintf("p%d", i), In: "query"}
		own[i] = DocParam{Name: fmt.Sprintf("p%d", 2*i), In: "query", Type: "integer"}
	}
	return shared, own
}

// BenchmarkMergeParams tracks the merge's cost: ns/op grows roughly tenfold per tenfold size step, where the
// quadratic merge grew about a hundredfold (1.8 ms at 1,000 parameters, 172 ms at 10,000).
func BenchmarkMergeParams(b *testing.B) {
	for _, n := range []int{100, 1_000, 10_000} {
		shared, own := wideParams(n)
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			for b.Loop() {
				mergeParams(shared, own)
			}
		})
	}
}
