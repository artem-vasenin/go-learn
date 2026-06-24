package main

import (
	"flag"
	"fmt"
	"learn/geo"
	"learn/weather"
)

func main() {
	city := flag.String("city", "Moscow", "Your city")
	format := flag.Int("format", 1, "Output format")
	flag.Parse()

	geoData, err := geo.GetLocation(*city, *format)
	if err != nil {
		fmt.Println(err.Error())
	}

	wData, err := weather.GetWeather(*geoData)
	if err != nil {
		fmt.Println(err.Error())
	}

	fmt.Println(wData)
}
