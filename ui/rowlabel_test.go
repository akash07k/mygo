package ui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
)

func TestTypeAheadLabelKeepsAccessibleRowNames(t *testing.T) {
	type item struct {
		id               int
		name, kind, find string
	}
	items := []item{{0, "Alpha", "Note", "First"}, {1, "Beta", "Bookmark", "Second"}, {2, "Gamma", "Note", "Zulu"}}
	for _, table := range []bool{false, true} {
		for _, rowLabelFirst := range []bool{false, true} {
			name := "List"
			if table {
				name = "Table"
			}
			if rowLabelFirst {
				name += " RowLabel first"
			} else {
				name += " TypeAheadLabel first"
			}
			t.Run(name, func(t *testing.T) {
				chosen := NewSignal(0)
				rowLabel := func(it item) string { return "Accessible " + it.name }
				findLabel := func(it item) string { return it.find }
				tt := NewTester(func() {
					if table {
						tb := Table(items, func(it item) int { return it.id },
							[]TableColumn{{Title: "Name"}, {Title: "Type"}},
							func(it item, col int) {
								if col == 0 {
									Text(it.name)
								} else {
									Text(it.kind)
								}
							}).Select(chosen).Style(style.Grow(1))
						if rowLabelFirst {
							tb.RowLabel(rowLabel).TypeAheadLabel(findLabel)
						} else {
							tb.TypeAheadLabel(findLabel).RowLabel(rowLabel)
						}
						tb.Rows.AutoFocus()
						return
					}
					list := List(items, func(it item) int { return it.id }, func(it item, r ListRow) {
						Text(it.name)
						Text(it.kind)
					}).Select(chosen).Style(style.Grow(1))
					if rowLabelFirst {
						list.RowLabel(rowLabel).TypeAheadLabel(findLabel)
					} else {
						list.TypeAheadLabel(findLabel).RowLabel(rowLabel)
					}
					list.AutoFocus()
				}, 400, 220)
				defer tt.Close()
				tt.UseScreenReader()
				tt.Frame()
				role := RoleListItem
				if table {
					role = RoleRow
				}
				if _, ok := tt.AccessByRole(role, "Accessible Alpha"); !ok {
					t.Fatal("TypeAheadLabel changed the row's accessible RowLabel name")
				}
				tt.Key(0, KeyZ)
				tt.Frame()
				if chosen.Peek() != 2 {
					t.Fatalf("type-ahead chose %d, want the Zulu row", chosen.Peek())
				}
			})
		}
	}
}

func TestTypeAheadLabelKeepsAutomaticNamesAndFindsOffscreenRows(t *testing.T) {
	type item struct {
		id               int
		name, kind, find string
	}
	items := make([]item, 100)
	made := map[int]bool{}
	for i := range items {
		items[i] = item{i, "Item " + string(rune('A'+i%26)), "Kind", "Other"}
	}
	items[99].name, items[99].find = "Last item", "Zulu"
	for _, table := range []bool{false, true} {
		t.Run(map[bool]string{false: "List", true: "Table"}[table], func(t *testing.T) {
			clear(made)
			chosen := NewSignal(0)
			tt := NewTester(func() {
				if table {
					tb := Table(items, func(it item) int { return it.id },
						[]TableColumn{{Title: "Name"}, {Title: "Type"}},
						func(it item, col int) {
							made[it.id] = true
							if col == 0 {
								Text(it.name)
							} else {
								Text(it.kind)
							}
						}).Select(chosen).TypeAheadLabel(func(it item) string { return it.find }).
						RowHeight(24).Style(style.Grow(1))
					tb.Rows.AutoFocus()
					return
				}
				List(items, func(it item) int { return it.id }, func(it item, r ListRow) {
					made[it.id] = true
					Text(it.name)
					Text(it.kind)
				}).Select(chosen).TypeAheadLabel(func(it item) string { return it.find }).
					RowHeight(24).AutoFocus().Style(style.Grow(1))
			}, 400, 120)
			defer tt.Close()
			tt.UseScreenReader()
			tt.Frame()
			if made[99] || len(made) >= len(items) {
				t.Fatalf("the off-screen row was made: %d of %d rows", len(made), len(items))
			}
			role := RoleListItem
			if table {
				role = RoleRow
			}
			if _, ok := tt.AccessByRole(role, "Item A Kind"); !ok {
				t.Fatal("TypeAheadLabel replaced the automatic accessible row name")
			}
			tt.Key(0, KeyZ)
			tt.Frame()
			if chosen.Peek() != 99 {
				t.Fatalf("type-ahead chose %d, want off-screen row 99", chosen.Peek())
			}
			if !made[99] {
				t.Fatal("choosing the off-screen match did not reveal it")
			}
		})
	}
}

func TestTableTypeAheadLabelWithVirtualColumns(t *testing.T) {
	type item struct {
		id   int
		name string
		find string
	}
	items := make([]item, 100)
	for i := range items {
		items[i] = item{i, "Item", "Other"}
	}
	items[99] = item{99, "Last item", "Zulu"}
	madeNameCell := map[int]bool{}
	chosen := NewSignal(0)
	columns := make([]TableColumn, 10)
	for i := range columns {
		columns[i] = TableColumn{Title: "Column", Width: 120}
	}
	tt := NewTester(func() {
		tb := Table(items, func(it item) int { return it.id }, columns, func(it item, col int) {
			if col == 0 {
				madeNameCell[it.id] = true
				Text(it.name)
			} else {
				Text("Detail")
			}
		}).Select(chosen).TypeAheadLabel(func(it item) string { return it.find }).
			RowHeight(24).VirtualColumns().Style(style.Grow(1))
		tb.Rows.AutoFocus()
	}, 400, 120)
	defer tt.Close()
	tt.Scroll(Point{250, 70}, 900, 0)
	tt.Frame()
	if madeNameCell[99] {
		t.Fatal("the off-screen row's semantic name cell was made before type-ahead")
	}
	tt.Key(0, KeyZ)
	tt.Frame()
	if chosen.Peek() != 99 {
		t.Fatalf("type-ahead chose %d, want off-screen row 99", chosen.Peek())
	}
	if madeNameCell[99] {
		t.Fatal("type-ahead made the semantic name cell while it was outside the virtual column window")
	}
}

func TestTableTypeAheadLabelIgnoresColumnOrder(t *testing.T) {
	type item struct {
		id   int
		name string
		find string
	}
	items := []item{{0, "Alpha", "First"}, {1, "Beta", "Second"}, {2, "Gamma", "Zulu"}}
	chosen := NewSignal(0)
	layout := NewSignalFunc(TableLayout{Order: []string{"Date", "Kind", "Name"}}, TableLayout.Equal)
	tt := NewTester(func() {
		tb := Table(items, func(it item) int { return it.id },
			[]TableColumn{{Title: "Name"}, {Title: "Kind"}, {Title: "Date"}},
			func(it item, col int) {
				switch col {
				case 0:
					Text(it.name)
				case 1:
					Text("Note")
				default:
					Text("Today")
				}
			}).Select(chosen).Columns(layout).
			TypeAheadLabel(func(it item) string { return it.find }).Style(style.Grow(1))
		tb.Rows.AutoFocus()
	}, 500, 200)
	defer tt.Close()
	tt.Key(0, KeyZ)
	tt.Frame()
	if chosen.Peek() != 2 {
		t.Fatalf("type-ahead after reordering columns chose %d, want 2", chosen.Peek())
	}
}

// A row's RowLabel name follows the signals its function reads, as a
// Label given a function does, in a List and in a Table's rows.
func TestRowLabelFollowsWhatItReads(t *testing.T) {
	for _, table := range []bool{false, true} {
		status := NewSignal("pending")
		label := func(s string) string { return s + ", " + status.Get() }
		tt := NewTester(func() {
			if table {
				Table([]string{"a.go", "b.go"}, func(s string) string { return s }, []TableColumn{{Title: "Name"}}, func(s string, col int) {
					Text(s)
				}).RowLabel(label).Style(style.Grow(1))
				return
			}
			List([]string{"a.go", "b.go"}, func(s string) string { return s }, func(s string, r ListRow) {
				Text(s)
			}).RowLabel(label).Style(style.Grow(1))
		}, 400, 300)
		tt.Frame()
		if _, ok := tt.AccessNamed("a.go, pending"); !ok {
			t.Fatalf("table %v: the row is not named as made", table)
		}
		status.Set("modified")
		tt.Frame()
		if _, ok := tt.AccessNamed("a.go, modified"); !ok {
			_, stale := tt.AccessNamed("a.go, pending")
			t.Errorf("table %v: the row's name did not follow its signal; still the first: %v", table, stale)
		}
	}
}

// A row the row function names with Label keeps that name, as it is made,
// as what it reads changes and as the row is placed again, while
// RowLabel's names still serve type-ahead.
func TestRowLabelKeepsTheRowsOwnLabel(t *testing.T) {
	status := NewSignal("pending")
	items := NewSignalFunc([]string{"a.go", "b.go"}, slices.Equal[[]string])
	chosen := NewSignal("")
	tt := NewTester(func() {
		List(items, func(s string) string { return s }, func(s string, r ListRow) {
			Text(s)
			r.Element().Label(func() string { return s + ", " + status.Get() })
		}).Select(chosen).RowLabel(func(s string) string { return s }).
			Label("files").Style(style.Grow(1))
	}, 400, 300)
	tt.Frame()
	if _, ok := tt.AccessNamed("a.go, pending"); !ok {
		t.Error("as made, the row lost its own Label")
	}
	status.Set("modified")
	tt.Frame()
	if _, ok := tt.AccessNamed("a.go, modified"); !ok {
		t.Error("its signal changed, the row lost its own Label")
	}
	items.Set([]string{"new.go", "a.go", "b.go"}) // a.go placed again, at row 1
	tt.Frame()
	if _, ok := tt.AccessNamed("a.go, modified"); !ok {
		t.Error("placed again, the row lost its own Label")
	}
	tt.Click("a.go, modified")
	tt.Key(0, KeyB)
	tt.Frame()
	if chosen.Peek() != "b.go" {
		t.Errorf("type-ahead chose %q, not b.go", chosen.Peek())
	}
}

// A Tree's and an OutlineTable's rows are named as a List's: the name
// follows what RowLabel reads, and a row's own Label wins.
func TestTreeRowLabel(t *testing.T) {
	kids := func(s string) []string {
		if s == "src" {
			return []string{"a.go"}
		}
		return nil
	}
	for _, outline := range []bool{false, true} {
		status := NewSignal("pending")
		label := func(s string) string { return s + ", " + status.Get() }
		tt := NewTester(func() {
			if outline {
				OutlineTable([]string{"src", "b.go"}, func(s string) string { return s }, kids, []TableColumn{{Title: "Name"}}, func(s string, col int) {
					Text(s)
				}).Expanded(NewSet("src")).RowLabel(label).Style(style.Grow(1))
				return
			}
			Tree([]string{"src", "b.go"}, func(s string) string { return s }, kids, func(s string, r TreeRow) {
				Text(s)
				if s == "b.go" {
					r.Element().Label(func() string { return "own " + status.Get() })
				}
			}).Expanded(NewSet("src")).RowLabel(label).Style(style.Grow(1))
		}, 400, 300)
		tt.Frame()
		if _, ok := tt.AccessNamed("own pending"); !outline && !ok {
			t.Error("as made, a tree row lost its own Label")
		}
		status.Set("modified")
		tt.Frame()
		if _, ok := tt.AccessNamed("a.go, modified"); !ok {
			t.Errorf("outline %v: the row's name did not follow its signal", outline)
		}
		if _, ok := tt.AccessNamed("own modified"); !outline && !ok {
			t.Error("a tree row lost its own Label")
		}
	}
}
