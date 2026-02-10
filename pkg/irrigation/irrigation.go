// Package irrigation — простой расчёт полива: площадь, вода, запас, отчёт.
package irrigation

import "fmt"

// PlotArea считает площадь участка (м²).
func PlotArea(length, width float64) (float64, error) {
	if length <= 0 || width <= 0 {
		return 0, fmt.Errorf("length и width должны быть > 0")
	}
	return length * width, nil
}

// WaterNeeded считает нужную воду (литры) по площади и норме л/м².
func WaterNeeded(area, litersPerM2 float64) (float64, error) {
	if area <= 0 || litersPerM2 <= 0 {
		return 0, fmt.Errorf("area и litersPerM2 должны быть > 0")
	}
	return area * litersPerM2, nil
}

// ApplyEvaporationReserve добавляет процент запаса к литрам (через указатель).
func ApplyEvaporationReserve(liters *float64, percent float64) error {
	if liters == nil {
		return fmt.Errorf("liters == nil")
	}
	if percent < 0 || percent > 100 {
		return fmt.Errorf("percent должен быть 0..100")
	}
	*liters = *liters * (1 + percent/100)
	return nil
}

// FormatIrrigationReport формирует строку отчёта.
func FormatIrrigationReport(field string, area, liters float64) (string, error) {
	if field == "" {
		return "", fmt.Errorf("field пустой")
	}
	return fmt.Sprintf("Участок: %s | Площадь: %.2f м² | Вода: %.3f л", field, area, liters), nil
}
