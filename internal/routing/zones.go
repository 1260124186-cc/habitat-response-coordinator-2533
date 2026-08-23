package routing

import "strings"

type Zone struct {
	Name          string
	Keywords      []string
	TravelMinutes int
}

func DefaultZones() []Zone {
	return []Zone{{Name: "north meadow", Keywords: []string{"north", "meadow", "ridge"}, TravelMinutes: 12}, {Name: "wetland edge", Keywords: []string{"wetland", "marsh", "pond"}, TravelMinutes: 20}, {Name: "forest trail", Keywords: []string{"forest", "trail", "wood"}, TravelMinutes: 30}}
}
func Locate(address string) Zone {
	value := strings.ToLower(address)
	for _, zone := range DefaultZones() {
		for _, keyword := range zone.Keywords {
			if strings.Contains(value, keyword) {
				return zone
			}
		}
	}
	return Zone{Name: "unmapped", TravelMinutes: 60}
}
func TravelEstimate(address string) int { return Locate(address).TravelMinutes }
func IsRemote(address string) bool      { return TravelEstimate(address) >= 45 }
func ZoneLabel(address string) string   { return Locate(address).Name }
