package main

import (
	"fmt"

	"lab4-variant13/pkg/irrigation"

	"github.com/fatih/color"
	"github.com/google/uuid"
)

func main() {
	field := "Огород"
	length := 10.0
	width := 5.0
	litersPerM2 := 4.0
	reservePercent := 10.0

	id := uuid.NewString()
	color.Cyan("ID отчёта: %s", id)

	area, err := irrigation.PlotArea(length, width)
	if err != nil {
		color.Red("Ошибка PlotArea: %v", err)
		return
	}

	liters, err := irrigation.WaterNeeded(area, litersPerM2)
	if err != nil {
		color.Red("Ошибка WaterNeeded: %v", err)
		return
	}

	err = irrigation.ApplyEvaporationReserve(&liters, reservePercent)
	if err != nil {
		color.Red("Ошибка ApplyEvaporationReserve: %v", err)
		return
	}

	report, err := irrigation.FormatIrrigationReport(field, area, liters)
	if err != nil {
		color.Red("Ошибка FormatIrrigationReport: %v", err)
		return
	}

	fmt.Printf("Площадь: %.2f м²\n", area)
	fmt.Printf("Вода: %.3f л\n", liters)
	color.Green("%s\n", report)
}
