package solves

var (
	d2WaypointsMapping map[rune]int = map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	d2WaypointsLength int = len(d2WaypointsMapping)
)

// Initial waypoint color.
const d2InitialPoint rune = 'r'

// Returns the int index based on a color waypoint rune.
func d2GetIndex(r rune) int {
	return d2WaypointsMapping[r]
}

// Returns the distance between the a and b waypoint runes (going from a to b). Already does the
// counting when waypoint sequence looping.
func d2GetDistance(a, b rune) int {
	var dist int
	if dist = d2GetIndex(b) - d2GetIndex(a); dist < 1 {
		dist += d2WaypointsLength
	}
	return dist
}

// Does the walking on the waypoint input (rune sequence) and returns the walked length.
func d2RobotWalk(sequence []rune) int64 {
	currentWaypoint := d2InitialPoint
	walkDistance := 0

	for _, w := range sequence {
		walkDistance += d2GetDistance(currentWaypoint, w)
		currentWaypoint = w
	}

	return int64(walkDistance)
}

func d2s1(input string) int64 {
	return d2RobotWalk([]rune(input))
}

func d2s2(input string) int64 {
	seqs := make([][]rune, d2WaypointsLength)

	for _, r := range input {
		var index int
		if index = d2WaypointsLength - d2GetIndex(r); index == d2WaypointsLength {
			index = 0
		}
		seqs[index] = append(seqs[index], r)
	}

	newBuffer := make([]rune, 0, len(input))

	for _, seq := range seqs {
		newBuffer = append(newBuffer, seq...)
	}

	return d2RobotWalk(newBuffer)
}

// rybryb
// 624624
// 664422
