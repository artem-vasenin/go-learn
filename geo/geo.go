package geo

import (
	"encoding/json"
	"io"
	"net/http"
)

type GeoData struct {
	City   string `json:"city"`
	Format int    `json:"format"`
}

func GetLocation(city string, format int) (*GeoData, error) {
	var geo, tmpGeo GeoData
	if city != "" || format != 0 {
		if city != "" {
			geo.City = city
		}
		geo.Format = format
		return &geo, nil
	}

	res, err := http.Get("https://ipapi.co/json")
	defer res.Body.Close()
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(body, &tmpGeo)
	if err != nil {
		return nil, err
	}
	geo.City = tmpGeo.City
	geo.Format = format
	return &geo, nil
}
