package dispatch

import (
	"sort"
)

type Bucket struct {
	Name  string
	Items []Item
}

func BucketBySeverity(items []Item) []Bucket {
	groups := map[string][]Item{}
	for _, item := range items {
		groups[string(item.Incident.Severity)] = append(groups[string(item.Incident.Severity)], item)
	}
	names := []string{"high", "medium", "low"}
	out := make([]Bucket, 0, 3)
	for _, name := range names {
		if group, ok := groups[name]; ok {
			sort.SliceStable(group, func(i, j int) bool { return group[i].Incident.CreatedAt.Before(group[j].Incident.CreatedAt) })
			out = append(out, Bucket{Name: name, Items: group})
		}
	}
	return out
}
func Flatten(buckets []Bucket) []Item {
	out := []Item{}
	for _, bucket := range buckets {
		out = append(out, bucket.Items...)
	}
	return out
}
func Total(buckets []Bucket) int {
	n := 0
	for _, bucket := range buckets {
		n += len(bucket.Items)
	}
	return n
}
func ContainsIncident(b Bucket, id string) bool {
	for _, item := range b.Items {
		if item.Incident.ID == id {
			return true
		}
	}
	return false
}
