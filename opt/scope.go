package opt

import (
	"encoding/binary"
	"hash"
	"sort"
	"strings"

	"github.com/georgewfraser/calvinist/zetasql"
)

// Scope tracks all the columns that are accessible at a particular node in the query plan.
// These columns move upwards from scans in the leaves of the query plan.
// Note that correlated subqueries allow us to access columns in the parameters of the subqquery,
// for example LogicalSingleJoin.Parameters, which do not come from the leaves of the query plan.
// TODO: it is somewhat vague right now whether correlated columns belong in Scope.
// convert.go places them in Scope, but the transformations in rules.go may eliminate
// correlated columns while manipulating the plan. Ideally we would be consistent.
// TODO this should be merged into logicalProps, that's how it is in Columbia and it just makes sense
type Scope map[int64]*zetasql.ResolvedColumnProto

func (s Scope) Size() int {
	return len(s)
}

func (s Scope) Contains(c *zetasql.ResolvedColumnProto) bool {
	_, has := s[*c.ColumnId]
	return has
}

func (s Scope) ContainsAny(that Scope) bool {
	for _, c := range that {
		if s.Contains(c) {
			return true
		}
	}
	return false
}

func (s Scope) ContainsAll(that Scope) bool {
	for _, c := range that {
		if !s.Contains(c) {
			return false
		}
	}
	return true
}

func (s Scope) Union(that Scope) Scope {
	either := make(Scope, len(s)+len(that))
	for _, c := range s {
		either[*c.ColumnId] = c
	}
	either.Merge(that)
	return either
}

func (s Scope) Merge(that Scope) {
	for _, c := range that {
		s.Add(c)
	}
}

func (s Scope) AddAll(cs ...*zetasql.ResolvedColumnProto) {
	for _, c := range cs {
		s.Add(c)
	}
}

func (s Scope) Add(c *zetasql.ResolvedColumnProto) {
	s[*c.ColumnId] = c
}

func (s Scope) Intersection(that Scope) Scope {
	both := make(Scope)
	for _, c := range s {
		if that.Contains(c) {
			both[*c.ColumnId] = c
		}
	}
	return both
}

func (s Scope) RemoveAll(that Scope) {
	for _, c := range that {
		delete(s, *c.ColumnId)
	}
}

type columnSorter []*zetasql.ResolvedColumnProto

func (cs columnSorter) Len() int           { return len(cs) }
func (cs columnSorter) Less(i, j int) bool { return *cs[i].ColumnId < *cs[j].ColumnId }
func (cs columnSorter) Swap(i, j int)      { cs[i], cs[j] = cs[j], cs[i] }

func (s Scope) String() string {
	var cs columnSorter
	for _, c := range s {
		cs = append(cs, c)
	}
	sort.Sort(cs)
	var str strings.Builder
	str.WriteRune('[')
	for i, c := range cs {
		str.WriteString(*c.TableName)
		str.WriteRune('.')
		str.WriteString(*c.Name)
		if i < len(cs)-1 {
			str.WriteRune(' ')
		}
	}
	str.WriteRune(']')
	return str.String()
}

func (s Scope) hash(h hash.Hash32) {
	var mask int64
	for c := range s {
		mask = mask ^ c
	}
	binary.Write(h, binary.LittleEndian, mask)
}

func (s Scope) equal(that Scope) bool {
	if s.Size() != that.Size() {
		return false
	}
	for c := range s {
		if _, has := that[c]; !has {
			return false
		}
	}
	return true
}

func makeScope(columns ...*zetasql.ResolvedColumnProto) Scope {
	s := make(Scope)
	for _, c := range columns {
		s[*c.ColumnId] = c
	}
	return s
}

var emptyScope = makeScope()
