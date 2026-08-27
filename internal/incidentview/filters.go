package incidentview

import (
	"example.com/habitat-response-coordinator/internal/model"
	"sort"
)

type Collection struct{ Items []View }

func NewCollection(items []View) Collection { return Collection{Items: append([]View(nil), items...)} }
func (c Collection) Open() Collection {
	out := []View{}
	for _, item := range c.Items {
		if item.Status != model.StatusClosed {
			out = append(out, item)
		}
	}
	return Collection{Items: out}
}
func (c Collection) SortPriority() Collection {
	out := append([]View(nil), c.Items...)
	sort.SliceStable(out, func(i, j int) bool { return Compare(out[i], out[j]) })
	return Collection{Items: out}
}
func (c Collection) Find(id string) (View, bool) {
	for _, item := range c.Items {
		if item.ID == id {
			return item, true
		}
	}
	return View{}, false
}
func (c Collection) IDs() []string {
	out := make([]string, 0, len(c.Items))
	for _, item := range c.Items {
		out = append(out, item.ID)
	}
	return out
}
func (c Collection) Count() int { return len(c.Items) }
