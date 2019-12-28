package opt

import "github.com/georgewfraser/calvinist/zetasql"

type Scope struct {
	columns []*zetasql.ResolvedColumnProto
	set     map[int64]bool
}

func (s Scope) ContainsAll(that Scope) bool {
	for c := range that.set {
		if _, has := s.set[c]; !has {
			return false
		}
	}
	return true
}

func (s Scope) Union(that Scope) Scope {
	var columns []*zetasql.ResolvedColumnProto
	columns = append(columns, s.columns...)
	columns = append(columns, that.columns...)
	return makeScope(columns...)
}

func makeScope(columns ...*zetasql.ResolvedColumnProto) Scope {
	var s Scope
	s.columns = columns
	s.set = make(map[int64]bool, len(columns))
	for _, c := range columns {
		s.set[*c.ColumnId] = true
	}
	return s
}

var emptyScope = makeScope()
