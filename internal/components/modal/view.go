package modal

const (
	Compact float32 = 320
	Form    float32 = 360
	Wide    float32 = 760
)

func Width(windowWidth, preferred float32) float32 {
	return min(preferred, max(0, windowWidth-40))
}
