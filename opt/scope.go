package opt

import (
	"sort"
	"strings"

	"github.com/georgewfraser/calvinist/zetasql"
)

type Scope map[int64]*zetasql.ResolvedColumnProto

func (s Scope) ContainsAll(that Scope) bool {
	for c := range that {
		if _, has := s[c]; !has {
			return false
		}
	}
	return true
}

func (s Scope) Union(that Scope) Scope {
	both := make(Scope, len(s)+len(that))
	for _, c := range s {
		both[*c.ColumnId] = c
	}
	for _, c := range that {
		both[*c.ColumnId] = c
	}
	return both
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

func makeScope(columns ...*zetasql.ResolvedColumnProto) Scope {
	s := make(Scope, len(columns))
	for _, c := range columns {
		s[*c.ColumnId] = c
	}
	return s
}

var emptyScope = makeScope()
