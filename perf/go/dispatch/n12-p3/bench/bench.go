package bench

import "strconv"

var (
	SelLane string
	SelSrc  = -1
	SelVal  int
	Sinks   = map[int]any{}
)

func Source(k int) int {
	if SelLane == "int" && SelSrc == k {
		return SelVal
	}
	return 100 + k
}

func SourceString(k int) string {
	if SelLane == "string" && SelSrc == k {
		return "src" + strconv.Itoa(SelVal)
	}
	return "c" + strconv.Itoa(k)
}

func Sink(j, v int) { Sinks[j] = v }

func SinkString(j int, v string) { Sinks[j] = v }
