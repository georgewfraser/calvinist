package txns

import (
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
	return s[i].Key.Compare(s[j].Key) < 0
}
func (s rowSorter) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}
