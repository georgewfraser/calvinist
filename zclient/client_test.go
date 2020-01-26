package zclient_test

import (
	"testing"

	"github.com/georgewfraser/calvinist/zclient"
	"github.com/georgewfraser/calvinist/zetasql"
	"github.com/golang/protobuf/proto"
)

func TestSplit(t *testing.T) {
	_, offset, err := zclient.Analyze("select 1; select 2", 0, zclient.EmptyCatalog())
	if err != nil {
		t.Error(err)
	}
	_, offset, err = zclient.Analyze("select 1; select 2", offset, zclient.EmptyCatalog())
	if err != nil {
		t.Error(err)
	}
}

func TestNonDefaultFunction(t *testing.T) {
	_, _, err := zclient.Analyze(`select -numeric '1.0'`, 0, zclient.EmptyCatalog())
	if err != nil {
		t.Error(err)
	}
}

func TestAnalyze(t *testing.T) {
	resp, _, err := zclient.Analyze(`select first_name like 'A%', count(*) from person group by 1`, 0, AdventureWorks())
	if err != nil {
		t.Error(err)
	}
	println(proto.MarshalTextString(resp))
}

func TestIdAssignment(t *testing.T) {
	fooId, barId := int64(100), int64(200)
	foo, bar, id := "foo", "bar", "id"
	cat := &zetasql.SimpleCatalogProto{
		Table: []*zetasql.SimpleTableProto{
			&zetasql.SimpleTableProto{
				Name:            &foo,
				SerializationId: &fooId,
				Column: []*zetasql.SimpleColumnProto{
					&zetasql.SimpleColumnProto{
						Name: &id,
						Type: &zetasql.TypeProto{TypeKind: zetasql.TypeKind_TYPE_INT64.Enum()},
					},
				},
			},
			&zetasql.SimpleTableProto{
				Name:            &bar,
				SerializationId: &barId,
				Column: []*zetasql.SimpleColumnProto{
					&zetasql.SimpleColumnProto{
						Name: &id,
						Type: &zetasql.TypeProto{TypeKind: zetasql.TypeKind_TYPE_INT64.Enum()},
					},
				},
			},
		},
	}
	// ZetaSQL seems to assign columns ids that are unique *within* the current query
	stmt, _, err := zclient.Analyze(`select foo1.id, foo2.id, bar.id from foo foo1, foo foo2, bar`, 0, cat)
	if err != nil {
		t.Error(err)
		return
	}
	columns := stmt.GetResolvedQueryStmtNode().OutputColumnList
	one, two, three := columns[0].GetColumn().GetColumnId(), columns[1].GetColumn().GetColumnId(), columns[2].GetColumn().GetColumnId()
	if one != 1 {
		t.Error(one)
	}
	if two != 2 {
		t.Error(two)
	}
	if three != 3 {
		t.Error(three)
	}
	// Table ids are *not* unique within the query
	join1 := stmt.GetResolvedQueryStmtNode().GetQuery().GetResolvedProjectScanNode().GetInputScan().GetResolvedJoinScanNode()
	join2 := join1.GetLeftScan().GetResolvedJoinScanNode()
	foo1 := join2.GetLeftScan().GetResolvedTableScanNode().GetTable().GetSerializationId()
	foo2 := join2.GetRightScan().GetResolvedTableScanNode().GetTable().GetSerializationId()
	bar1 := join1.GetRightScan().GetResolvedTableScanNode().GetTable().GetSerializationId()
	if foo1 != 100 {
		t.Error(foo1)
	}
	if foo2 != 100 {
		t.Error(foo1)
	}
	if bar1 != 200 {
		t.Error(foo1)
	}
	// In a new query, the counter resets, so bar is now 1 instead of 3
	stmt, _, err = zclient.Analyze(`select id from bar`, 0, cat)
	if err != nil {
		t.Error(err)
		return
	}
	columns = stmt.GetResolvedQueryStmtNode().OutputColumnList
	one = columns[0].GetColumn().GetColumnId()
	if one != 1 {
		t.Error(one)
	}
}

func AdventureWorks() *zetasql.SimpleCatalogProto {
	accountNumber := column("account_number", zetasql.TypeKind_TYPE_UINT64)
	customerID := column("customer_id", zetasql.TypeKind_TYPE_UINT64)
	firstName := column("first_name", zetasql.TypeKind_TYPE_STRING)
	lastName := column("last_name", zetasql.TypeKind_TYPE_STRING)
	modifiedDate := column("modified_date", zetasql.TypeKind_TYPE_TIMESTAMP)
	name := column("name", zetasql.TypeKind_TYPE_STRING)
	personID := column("person_id", zetasql.TypeKind_TYPE_UINT64)
	storeID := column("store_id", zetasql.TypeKind_TYPE_UINT64)

	customer := table("customer", customerID, personID, storeID, accountNumber, modifiedDate)
	person := table("person", personID, firstName, lastName, modifiedDate)
	store := table("store", storeID, name, modifiedDate)

	schemaName := "aw"
	cat := zclient.EmptyCatalog()
	cat.Name = &schemaName
	cat.Table = []*zetasql.SimpleTableProto{customer, person, store}

	return cat
}

var tableCount int64 = 0

func table(name string, columns ...*zetasql.SimpleColumnProto) *zetasql.SimpleTableProto {
	id := tableCount
	tableCount++
	return &zetasql.SimpleTableProto{
		Name:            &name,
		Column:          columns,
		SerializationId: &id,
	}
}

func column(name string, typeKind zetasql.TypeKind) *zetasql.SimpleColumnProto {
	return &zetasql.SimpleColumnProto{
		Name: &name,
		Type: &zetasql.TypeProto{
			TypeKind: &typeKind,
		},
	}
}
