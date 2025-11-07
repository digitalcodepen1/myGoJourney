package piscine

func PodiumPosition(podium [][]string) [][]string {
	for a, b := 0, len(podium)-1; a < j; a, b = a+1, b-1 {
		podium[a], podium[b] = podium[b], podium[a]
	}
	return podium
}
