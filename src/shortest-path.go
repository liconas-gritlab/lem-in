package main

type Path struct {
	steps []Link
}

func FindShortestPath(graph Graph) (Path, error) {
	// Must handle negative edge weights (E.g., Bellman-Ford).
	// Must return THE shortest path.

	// If no path is found use:
	//return Path{}, IDF_Err("no path found")

	// If any path exists, error MUST be nil:
	return Path{}, nil
}