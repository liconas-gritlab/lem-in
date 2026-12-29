package main

import (
	"strings"
	"errors"
	"strconv"
)

const (
	StartCommand = "##start"
	EndCommand = "##end"
)

type Graph struct {
	number_of_ants int
	nodes []string
	links []Link
	start string
	end string
}

type Link struct {
	from string
	to string
}

func IDF_Err(err string) error {
	return errors.New("invalid data format, " + err)
}

func removeInactive(lines []string) []string {
	var result []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || (line[0] == '#' && line != StartCommand && line != EndCommand) {
			continue
		}
		result = append(result, line)
	}
	return result
}

func lineToNode(line string) (string, bool) {
	var result string
	words := strings.Fields(line)
	if len(words) != 3 {
		return result, false
	}
	name := words[0]
	result = name
	_, x_err := strconv.Atoi(words[1])
	_, y_err := strconv.Atoi(words[2])
	if name[0] == 'L' || x_err != nil || y_err != nil {
		return result, false
	}
	return result, true
}

func lineToLink(line string, valid_nodes []string) (Link, error) {
	result := Link{}
	endpoints := strings.Split(line, "-")

	if len(endpoints) != 2 || endpoints[0] == endpoints[1] { // No self-links
		return result, IDF_Err("invalid link format")
	}

	// Validate existence of and store both nodes
	for _, node := range valid_nodes {
		switch node {
		case endpoints[0]:
			result.from = node
		case endpoints[1]:
			result.to = node
		}
	}
	if result.from == "" || result.to == "" {
		return result, IDF_Err("invalid nodes")
	}

	return result, nil
}

func parseGraph(lines []string) (Graph, error) {
	lines = removeInactive(lines)
	var result Graph
	const out_of_lines_message = "insufficient lines"
	if len(lines) < 1 {
		return result, IDF_Err(out_of_lines_message)
	}

	// Number of ants
	number_of_ants, err := strconv.Atoi(lines[0])
	if err != nil || number_of_ants <= 0 {
		return result, IDF_Err("invalid ant declaration")
	}
	result.number_of_ants = number_of_ants
	lines = lines[1:]
	if len(lines) < 1 {
		return result, IDF_Err(out_of_lines_message)
	}

	// Check for duplicate commands
	start_declared, end_declared := 0, 0
	for _, line := range lines {
		switch line {
		case StartCommand:
			start_declared++
		case EndCommand:
			end_declared++
		}
	}
	if start_declared > 1 || end_declared > 1 {
		return result, IDF_Err("each command must appear exactly once")
	}

	// Node declarations
	start_set, end_set := false, false
	i := 0
	outer:
	for ; i < len(lines); i++ { 
		line := lines[i]

		switch line {
		case StartCommand:
			start_set = true
			continue
		case EndCommand:
			end_set = true
			continue
		default:
			node, valid := lineToNode(line)
			if !valid {
				break outer
			} 
			if result.start == "" && start_set {
				result.start = node
			} else if result.end == "" && end_set {
				result.end = node
			}
			result.nodes = append(result.nodes, node)
		}
	}
	
	if result.start == "" || result.end == "" { // If endpoints set, line may be part of links section
		return result, IDF_Err("invalid node declaration")
	}

	lines = lines[i:]
	if len(lines) < 1 {
		return result, IDF_Err(out_of_lines_message)
	}

	// Parse links
	for _, line := range lines {
		link, err := lineToLink(line, result.nodes)
		if err != nil {
			return result, err
		}
		result.links = append(result.links, link)
	}

	return result, nil
}

func validateGraph(graph Graph) error {
	// Check for repeat nodes
	for i, node := range graph.nodes {
		for _, candidate := range graph.nodes[i+1:] {
			if node == candidate {
				return IDF_Err("repeat nodes detected")
			}
		}
	}

	// Check for repeat links
	for i, link := range graph.links {
		for _, candidate := range graph.links[i+1:] {
			if 	(link.from == candidate.from && link.to == candidate.to) ||
				(link.from == candidate.to && link.to == candidate.from) {
				return IDF_Err("repeat links detected")
			}
		}
	}

	// Check that some path exists
	_, err := FindShortestPath(graph)
	return err
}

func GenerateValidGraph(source string) (Graph, error) {
	lines := strings.Split(
		strings.ReplaceAll(source, "\r\n", "\n"),
		"\n")

	graph, err := parseGraph(lines)
	if (err != nil) {
		return graph, err
	}

	err = validateGraph(graph)
	return graph, err
}
