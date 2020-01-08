package opt

import (
	"sort"

	"github.com/georgewfraser/calvinist/zetasql"
)

// Schema tracks all the columns that are accessible at a particular node in the query plan.
// These columns move upwards from scans in the leaves of the query plan.
// Note that correlated subqueries allow us to access columns in the parameters of the subqquery,
// for example LogicalSingleJoin.Parameters, which do not come from the leaves of the query plan.
// TODO: it is somewhat vague right now whether correlated columns belong in Schema.
// convert.go places them in Schema, but the transformations in rules.go may eliminate
// correlated columns while manipulating the plan. Ideally we would be consistent.
// TODO this should be merged into logicalProps, that's how it is in Columbia and it just makes sense
type Schema map[int64]*zetasql.ResolvedColumnProto

func (s Schema) Size() int {
	return len(s)
}

func (s Schema) Contains(c *zetasql.ResolvedColumnProto) bool {
	_, has := s[*c.ColumnId]
	return has
}

func (s Schema) ContainsAny(that Schema) bool {
	for _, c := range that {
		if s.Contains(c) {
			return true
		}
	}
	return false
}

func (s Schema) ContainsAll(that Schema) bool {
	for _, c := range that {
		if !s.Contains(c) {
			return false
		}
	}
	return true
}

func (s Schema) Union(that Schema) Schema {
	either := make(Schema, len(s)+len(that))
	for _, c := range s {
		either[*c.ColumnId] = c
	}
	either.Merge(that)
	return either
}

func (s Schema) Merge(that Schema) {
	for _, c := range that {
		s.Add(c)
	}
}

func (s Schema) AddAll(cs ...*zetasql.ResolvedColumnProto) {
	for _, c := range cs {
		s.Add(c)
	}
}

func (s Schema) Add(c *zetasql.ResolvedColumnProto) {
	s[*c.ColumnId] = c
}

func (s Schema) Intersection(that Schema) Schema {
	both := make(Schema)
	for _, c := range s {
		if that.Contains(c) {
			both[*c.ColumnId] = c
		}
	}
	return both
}

func (s Schema) RemoveAll(that Schema) {
	for _, c := range that {
		delete(s, *c.ColumnId)
	}
}

type columnSorter []*zetasql.ResolvedColumnProto

func (list columnSorter) Len() int           { return len(list) }
func (list columnSorter) Less(i, j int) bool { return *list[i].ColumnId < *list[j].ColumnId }
func (list columnSorter) Swap(i, j int)      { list[i], list[j] = list[j], list[i] }

func (s Schema) Columns() []*zetasql.ResolvedColumnProto {
	var cs columnSorter
	for _, c := range s {
		cs = append(cs, c)
	}
	sort.Sort(cs)
	return cs
}

func makeSchema(columns ...*zetasql.ResolvedColumnProto) Schema {
	s := make(Schema)
	for _, c := range columns {
		s[*c.ColumnId] = c
	}
	return s
}

var emptySchema = makeSchema()
