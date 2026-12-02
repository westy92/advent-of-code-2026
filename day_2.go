package main

func init() {
	buildDistanceMap()
}

func day2part1(lines []string) int {
	// repeating sequence "roygbv"
	var distance = 0

	var currentColor = 'r'
	for _, char := range lines[0] {
		distance += distanceBetweenColors(currentColor, char)
		currentColor = char
	}

	return distance
}

var colors = []rune{'r', 'o', 'y', 'g', 'b', 'v'}
var distances = map[rune]map[rune]int{}

func distanceBetweenColors(color1, color2 rune) int {
	return distances[color1][color2]
}

func buildDistanceMap() {
	for i, color1 := range colors {
		distances[color1] = map[rune]int{}
		for j, color2 := range colors {
			if i == j {
				distances[color1][color2] = len(colors)
			} else {
				distance := j - i
				if distance < 0 {
					distance += len(colors)
				}
				distances[color1][color2] = distance
			}
		}
	}
}

func day2part2(lines []string) int {
	var distance = 0
	var waypointCounts = map[rune]int{}

	// count options
	for _, char := range lines[0] {
		waypointCounts[char]++
	}

	var currentColor = 'r'
	// waypoints remain
	for len(waypointCounts) > 0 {
		var nextColorCandidate = currentColor
		var nextColorDistance = 0

		// same color remains - max distance
		if waypointCounts[currentColor] > 0 {
			nextColorCandidate = currentColor
			nextColorDistance = distanceBetweenColors(currentColor, currentColor)
		} else {
			// find longest remaining path
			for color := range waypointCounts {
				var d = distanceBetweenColors(currentColor, color)
				if d > nextColorDistance {
					nextColorCandidate = color
					nextColorDistance = d
				}
			}
		}

		distance += nextColorDistance
		waypointCounts[nextColorCandidate]--
		if waypointCounts[nextColorCandidate] == 0 {
			delete(waypointCounts, nextColorCandidate)
		}
		currentColor = nextColorCandidate
	}

	return distance
}
