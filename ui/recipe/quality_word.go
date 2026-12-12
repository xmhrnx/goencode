package recipe

func qualityWord(f float64) string {
	switch {
	case f < 0.2:
		return "Smallest"
	case f < 0.4:
		return "Compact"
	case f < 0.62:
		return "Balanced"
	case f < 0.82:
		return "High"
	default:
		return "Near lossless"
	}
}
