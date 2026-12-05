package main

import (
	"cmp"
	"fmt"
	"slices"

	"advent-of-code-2026/aoc"
)

var waypoints = map[rune]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

var optimizedWaypoints = map[rune]int{
	'r': 6,
	'v': 5,
	'b': 4,
	'g': 3,
	'y': 2,
	'o': 1,
}

func moveNextStep(nextWaypoint rune, currentPos int, totalDistance int) (int, int) {
	next := waypoints[nextWaypoint]
	if next == currentPos {
		totalDistance += 6
		return next, totalDistance
	} else {
		totalDistance += aoc.Mod((next - currentPos), 6)
		return next, totalDistance
	}
}

func optimizeOrder(s string) []rune {
	runes := []rune(s)
	slices.SortFunc(runes, func(a, b rune) int {
		return cmp.Compare(optimizedWaypoints[b], optimizedWaypoints[a])
	})
	return runes
}

func main() {
	test := "byvryoororyvbvrryrroyoovrrvvorroybryrvorbobyooyyrorvyvvovoboroyoyoyovobovorvyrorbovryvvoryrvyoorvroooyyvyyyrvobbovoyorrroobryovoborvrvyrororbvoryrvyyrrrbborovryvovbyoyryoyyyrobbovrbbyrrvovrooorvoooorovboorbrvbroorvyrbbyoyyyrrbvyyyryvyrovrbrbryrobbvbroovovvyoyyryyvbryvybororooryooyorrrorvyovooyyyryvobrrvyrvvoovoyvobobyvvybryrooryorbvryborbvbooorrrbyobovrroyoovroborrvbyyybbrobbrrvroovvoovororrbbbyoyyobobyryrbryryorvbvorvrvoybrryoorrryrvoooyyoyvrobroyoyvbyyryoryvobyobbyobvvybrrbrvvvorvyrrbyvoorbyyoroorvbyovooorrryborryboorbybybyrbobrorroyrryooyooyborrbbobooroyboroybvrorororrvrrrbooooyobryyvvoroovyboyrrbyyoyvyooborovrrvboobovryovovbrvororoobobbryorrybboborryyoryryrvrryoyobryrybbrobryryrrovyyryvvoorboroyrroyboovovorryrybboybooyboobboyrrrrooyrorvyrrvyrvvoooovrvrrbrobbryoyrrrvvorryorrrrvorbyyoobrrvrboobvoyoyrbooryrbvbrobvoyyyovyoorvvvyovroobryorvbborvyoyrryyorrvoboyooyobvbryorryrvbyororryrvyyobvrroroorroovryryvbyvroyyyvoyoyryoryoyrbrvryyvboyyorvrrovorryovbryoobboyryrrbvrbybbbooobbvobbrvyyovry"
	// smallTest := "roygbvroygbvroygbv"
	result := optimizeOrder(test)

	startingPoint := waypoints['r']
	distanceTraveled := 0
	currentPosition := startingPoint

	for _, v := range test {
		currentPosition, distanceTraveled = moveNextStep(v, currentPosition, distanceTraveled)
	}

	fmt.Println("Part 1 Distance Traveled:", distanceTraveled)

	startingPoint = waypoints['r']
	distanceTraveled = 0
	currentPosition = startingPoint

	for _, v := range result {
		currentPosition, distanceTraveled = moveNextStep(v, currentPosition, distanceTraveled)
	}
	fmt.Println("Part 2 Distance Traveled: ", distanceTraveled)
}
