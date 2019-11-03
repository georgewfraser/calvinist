package txns

import (
	"bytes"
	"sort"
)

func SortRows(rows []Row) {
	sort.Sort(rowSorter(rows))
}

type rowSorter []Row

func (s rowSorter) Len() int {
	return len(s)
}
func (s rowSorter) Less(i, j int) bool {
	if s[i].Key.Table < s[j].Key.Table {
		return true
	}
	return bytes.Compare(s[i].Key.Key, s[j].Key.Key) < 0
}
func (s rowSorter) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}
