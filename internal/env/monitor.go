package env

const (
	TempAlertThreshold     = 35.0
	HumidityAlertThreshold = 85.0
)

func ThresholdHit(e Env) bool {
	return e.Temp >= TempAlertThreshold || e.Humidity >= HumidityAlertThreshold || e.Flood || e.Smoke
}
