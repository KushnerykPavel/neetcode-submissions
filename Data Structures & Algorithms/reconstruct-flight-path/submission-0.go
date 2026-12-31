func findItinerary(tickets [][]string) []string {
    graph := make(map[string][]string)

    for _, ticket := range tickets {
        from, to := ticket[0], ticket[1]
        graph[from] = append(graph[from], to)
    }

    // Обратная сортировка для удобного удаления
    // лексикографически минимального ребра.
    for _, destinations := range graph {
        sort.Sort(sort.Reverse(sort.StringSlice(destinations)))
    }

    result := make([]string, 0, len(tickets)+1)

    var dfs func(string)

    dfs = func(from string) {
        for len(graph[from]) > 0 {
            edges := graph[from]
            to := edges[len(edges)-1]

            graph[from] = edges[:len(edges)-1]

            dfs(to)
        }

        result = append(result, from)
    }

    dfs("JFK")

    slices.Reverse(result)

    return result
}
