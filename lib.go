package print

func sumFloat64(vals []float64) float64 {
	var sum float64
	for _, v := range vals {
		sum += v
	}
	return sum
}

func float64PtrToValue(val *float64) float64 {
	if val == nil {
		return 0
	}

	return *val
}
