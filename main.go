package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	data := []float64{100, 120, 115, 130, 140, 135, 150, 160, 155, 170}
	if len(os.Args) > 1 {
		for _, arg := range os.Args[1:] {
			if v, err := strconv.ParseFloat(arg, 64); err == nil {
				data = append(data, v)
			}
		}
	}
	avg := 0.0
	for _, v := range data {
		avg += v
	}
	avg /= float64(len(data))
	variance := 0.0
	for _, v := range data {
		variance += (v - avg) * (v - avg)
	}
	variance /= float64(len(data))
	stddev := math.Sqrt(variance)
	n := float64(len(data))
	sumX, sumY, sumXY, sumX2 := 0.0, 0.0, 0.0, 0.0
	for i, v := range data {
		x := float64(i)
		sumX += x
		sumY += v
		sumXY += x * v
		sumX2 += x * x
	}
	slope := (n*sumXY - sumX*sumY) / (n*sumX2 - sumX*sumX)
	intercept := (sumY - slope*sumX) / n
	next := slope*n + intercept
	fmt.Println("Predictive Analytics")
	fmt.Println("====================")
	fmt.Printf("Data points:  %d\n", len(data))
	fmt.Printf("Mean:         %.1f\n", avg)
	fmt.Printf("Std dev:      %.1f\n", stddev)
	fmt.Printf("Trend slope:  %.2f\n", slope)
	fmt.Printf("Next value:   %.1f (predicted)\n", next)
}