package weather

import (
	"io"
	"learn/geo"
	"net/http"
	"net/url"
	"strconv"
)

func GetWeather(g geo.GeoData) (string, error) {
	uri, err := url.Parse("https://wttr.in/" + g.City)
	params := url.Values{}
	params.Add("format", strconv.Itoa(g.Format))
	uri.RawQuery = params.Encode()
	if err != nil {
		return "", err
	}
	res, err := http.Get(uri.String())
	defer res.Body.Close()
	if err != nil {
		return "", err
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
