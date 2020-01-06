package opt

import (
	"fmt"
	"math"
	"reflect"
	"strings"

	"github.com/georgewfraser/calvinist/zetasql"
)

type (
	// LogicalGet implements the FROM clause.
	LogicalGet struct {
		Table      *zetasql.ResolvedTableScanProto
		Predicates []ScalarExpr
	}

	// LogicalFilter implements the WHERE/HAVING clauses.
	LogicalFilter struct {
		Predicates []ScalarExpr
	}

	// LogicalProject implements the SELECT clause.
	LogicalProject struct {
		Retain  []*zetasql.ResolvedColumnProto
		Compute []ScalarExpr
		As      []*zetasql.ResolvedColumnProto
	}

	// LogicalJoin implements the standard SQL joins, whether specified explicitly using JOIN or implicitly using FROM.
	LogicalJoin struct {
		JoinType   JoinType
		Predicates []ScalarExpr
	}

	// LogicalSingleJoin implements "Single Join" from http://btw2017.informatik.uni-stuttgart.de/slidesandpapers/F1-10-37/paper_web.pdf
	// The correlated subquery is always on the left.
	LogicalSingleJoin struct {
		Predicates []ScalarExpr
	}

	// LogicalMarkJoin implements "Mark Join" from http://btw2017.informatik.uni-stuttgart.de/slidesandpapers/F1-10-37/paper_web.pdf
	// The correlated subquery is always on the left.
	LogicalMarkJoin struct {
		Mark       *zetasql.ResolvedColumnProto
		Predicates []ScalarExpr
	}

	// LogicalWith implements with subquery as (_) _
	// The with-subquery is always on the left.
	LogicalWith struct {
		Name string
	}

	// LogicalGetWith reads the subquery that was created by LogicalWith.
	LogicalGetWith struct {
		With *zetasql.ResolvedWithRefScanProto
	}

	LogicalAggregate struct {
		GroupBy, Aggregate    []*zetasql.ResolvedColumnProto
		AggregateFns          []Function
		Distinct, IgnoreNulls []bool
		As                    []*zetasql.ResolvedColumnProto
	}

	LogicalLimit struct {
		Limit, Offset int
	}

	LogicalSort struct {
		OrderBy []*zetasql.ResolvedColumnProto
		Desc    []bool
	}

	LogicalSetOperation struct {
		Operation SetOp
		Distinct  bool
	}

	LogicalInsert struct {
		Table   *zetasql.ResolvedTableScanProto
		Columns []*zetasql.ResolvedColumnProto
		Rows    [][]ScalarExpr
	}

	LogicalUpdate struct {
		Targets, Values []*zetasql.ResolvedColumnProto
	}

	LogicalDelete struct {
		Table *zetasql.TableRefProto
	}

	LogicalDML struct {
		Op DML
	}
)

// JoinType differentiates the various types of join in LogicalJoin.
type JoinType int

const (
	InnerJoinType JoinType = iota
	// RightJoinType is used for both left and right joins.
	// When parsing a left join, we convert it to a right join by reversing the order of left and right.
	// The left side is the build side of the join.
	RightJoinType
	OuterJoinType
	// SemiJoinType indicates a semi-join like `select 1 from customer where store_id in (select store_id from store)`.
	// Note that the left side is the build side of the join, which is the reverse of the usual convention.
	SemiJoinType
	// AntiJoinType indicates an anti-join like `select 1 from customer where store_id not in (select store_id from store)`.
	// Note that like SemiJoinType, the left side is the build side of the join.
	AntiJoinType
)

func (op JoinType) String() string {
	switch op {
	case InnerJoinType:
		return "InnerJoinType"
	case RightJoinType:
		return "RightJoinType"
	case OuterJoinType:
		return "OuterJoinType"
	case SemiJoinType:
		return "SemiJoinType"
	case AntiJoinType:
		return "AntiJoinType"
	default:
		panic(op)
	}
}

type SetOp int

const (
	UnionOperation SetOp = iota
	IntersectOperation
	ExceptOperation
)

func (op SetOp) String() string {
	switch op {
	case UnionOperation:
		return "Union"
	case IntersectOperation:
		return "Intersect"
	case ExceptOperation:
		return "Except"
	default:
		panic(op)
	}
}

func (LogicalGet) operatorNode()          {}
func (LogicalFilter) operatorNode()       {}
func (LogicalProject) operatorNode()      {}
func (LogicalJoin) operatorNode()         {}
func (LogicalSingleJoin) operatorNode()   {}
func (LogicalMarkJoin) operatorNode()     {}
func (LogicalWith) operatorNode()         {}
func (LogicalGetWith) operatorNode()      {}
func (LogicalAggregate) operatorNode()    {}
func (LogicalLimit) operatorNode()        {}
func (LogicalSort) operatorNode()         {}
func (LogicalSetOperation) operatorNode() {}
func (LogicalInsert) operatorNode()       {}
func (LogicalUpdate) operatorNode()       {}
func (LogicalDelete) operatorNode()       {}
func (LogicalDML) operatorNode()          {}

func (LogicalGet) Type() OperatorType          { return LogicalGetType }
func (LogicalFilter) Type() OperatorType       { return LogicalFilterType }
func (LogicalProject) Type() OperatorType      { return LogicalProjectType }
func (LogicalJoin) Type() OperatorType         { return LogicalJoinType }
func (LogicalSingleJoin) Type() OperatorType   { return LogicalSingleJoinType }
func (LogicalMarkJoin) Type() OperatorType     { return LogicalMarkJoinType }
func (LogicalWith) Type() OperatorType         { return LogicalWithType }
func (LogicalGetWith) Type() OperatorType      { return LogicalGetWithType }
func (LogicalAggregate) Type() OperatorType    { return LogicalAggregateType }
func (LogicalLimit) Type() OperatorType        { return LogicalLimitType }
func (LogicalSort) Type() OperatorType         { return LogicalSortType }
func (LogicalSetOperation) Type() OperatorType { return LogicalSetOperationType }
func (LogicalInsert) Type() OperatorType       { return LogicalInsertType }
func (LogicalUpdate) Type() OperatorType       { return LogicalUpdateType }
func (LogicalDelete) Type() OperatorType       { return LogicalDeleteType }
func (LogicalDML) Type() OperatorType          { return LogicalDMLType }

func (op LogicalGet) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	writePredicates(op.Predicates, &s)
	if op.Table != nil {
		s.WriteRune(' ')
		s.WriteString(*op.Table.Table.FullName)
	}
	if verbose {
		for _, c := range op.Table.Parent.ColumnList {
			s.WriteRune(' ')
			s.WriteString(Column{c}.String())
		}
	}
	return s.String()
}
func (op LogicalFilter) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	writePredicates(op.Predicates, &s)
	return s.String()
}
func (op LogicalProject) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	for _, c := range op.Retain {
		s.WriteRune(' ')
		s.WriteString(Column{c}.String())
	}
	for i := range op.Compute {
		s.WriteRune(' ')
		s.WriteString(op.Compute[i].String())
		s.WriteRune(':')
		s.WriteString(Column{op.As[i]}.String())
	}
	return s.String()
}
func (op LogicalJoin) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(op.JoinType.String())
	writePredicates(op.Predicates, &s)
	return s.String()
}
func (op LogicalSingleJoin) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	writePredicates(op.Predicates, &s)
	return s.String()
}
func (op LogicalMarkJoin) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	writePredicates(op.Predicates, &s)
	return s.String()
}
func (op LogicalWith) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(op.Name)
	return s.String()
}
func (op LogicalGetWith) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(*op.With.WithQueryName)
	if verbose {
		for _, c := range op.With.Parent.ColumnList {
			s.WriteRune(' ')
			s.WriteString(Column{c}.String())
		}
	}
	return s.String()
}
func (op LogicalAggregate) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	for _, groupBy := range op.GroupBy {
		s.WriteRune(' ')
		s.WriteString(Column{groupBy}.String())
	}
	for i := range op.Aggregate {
		s.WriteString(" (")
		s.WriteString(op.AggregateFns[i].Name())
		if op.Distinct[i] {
			s.WriteString(" distinct")
		}
		if op.Aggregate[i] != nil {
			s.WriteRune(' ')
			s.WriteString(Column{op.Aggregate[i]}.String())
		}
		s.WriteString("):")
		s.WriteString(Column{op.As[i]}.String())
	}
	return s.String()
}
func (op LogicalLimit) String() string {
	return fmt.Sprintf("LogicalLimit %d %d", op.Limit, op.Offset)
}
func (op LogicalSort) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	for i := range op.OrderBy {
		s.WriteRune(' ')
		if op.Desc[i] {
			s.WriteRune('-')
		}
		s.WriteString(Column{op.OrderBy[i]}.String())
	}
	return s.String()
}
func (op LogicalSetOperation) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(op.Operation.String())
	if op.Distinct {
		s.WriteString(" Distinct")
	} else {
		s.WriteString(" All")
	}
	return s.String()
}
func (op LogicalInsert) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	s.WriteRune(' ')
	s.WriteString(*op.Table.Table.FullName)
	for _, c := range op.Columns {
		s.WriteRune(' ')
		s.WriteString(Column{c}.String())
	}
	if len(op.Rows) > 0 {
		s.WriteString(" [")
		for i, row := range op.Rows {
			s.WriteRune('(')
			for j, value := range row {
				s.WriteString(value.String())
				if j < len(row)-1 {
					s.WriteRune(' ')
				}
			}
			s.WriteRune(')')
			if i < len(op.Rows)-1 {
				s.WriteRune(' ')
			}
		}
		s.WriteRune(']')
	}
	return s.String()
}
func (op LogicalUpdate) String() string {
	var s strings.Builder
	s.WriteString(reflect.TypeOf(op).Name())
	for i := range op.Targets {
		s.WriteRune(' ')
		s.WriteString(Column{op.Targets[i]}.String())
		s.WriteRune('=')
		if op.Values[i] != nil {
			s.WriteString(Column{op.Values[i]}.String())
		} else {
			s.WriteString("default")
		}
	}
	return s.String()
}
func (op LogicalDelete) String() string {
	var s strings.Builder
	s.WriteString("LogicalDelete ")
	s.WriteString(*op.Table.FullName)
	return s.String()
}
func (op LogicalDML) String() string {
	var s strings.Builder
	s.WriteString("LogicalDML ")
	s.WriteString(op.Op.String())
	return s.String()
}

func (op LogicalSetOperation) cardinality(inputs []logicalProps) int64 {
	switch op.Operation {
	case UnionOperation:
		var sum int64
		for _, input := range inputs {
			sum += input.cardinality
		}
		return sum
	case IntersectOperation:
		var min int64 = math.MaxInt64
		for _, input := range inputs {
			if input.cardinality < min {
				min = input.cardinality
			}
		}
		return min
	case ExceptOperation:
		return inputs[0].cardinality / 2 // TODO
	default:
		panic(op.Operation)
	}
}
func (op LogicalJoin) cardinality(inputs []logicalProps) int64 {
	left, right := inputs[0].cardinality, inputs[1].cardinality
	if len(op.Predicates) == 0 {
		return left * right
	}
	switch op.JoinType {
	case InnerJoinType:
		return max(left, right)
	case RightJoinType:
		return right
	case OuterJoinType:
		return left + right
	case SemiJoinType:
		return right
	case AntiJoinType:
		return right
	default:
		panic(op.JoinType)
	}
}

func writePredicates(ps []ScalarExpr, s *strings.Builder) {
	for _, p := range ps {
		s.WriteRune(' ')
		s.WriteString(p.String())
	}
}

func max(i, j int64) int64 {
	if i > j {
		return i
	}
	return j
}
