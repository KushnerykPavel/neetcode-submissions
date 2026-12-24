type car struct {
	time float64
	position int 
}

func carFleet(target int, position []int, speed []int) int {
	cars := make([]car, 0, len(position))

	for i := range position {
		cars = append(cars, car{
			position: position[i],
			time: float64(target - position[i] )/float64(speed[i]),
		})
	}

	sort.Slice(cars, func(i, j int) bool{
		return cars[i].position > cars[j].position
	})

	fleets:=0
	minTimeAhead:=0.0

	for i := range cars{
		if cars[i].time > minTimeAhead {
			fleets++
			minTimeAhead = cars[i].time
		}
	}

	return fleets
}
