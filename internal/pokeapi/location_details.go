package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) LocationDetails(locationName *string) (RespLocationDetails, error) {
	url := baseURL + "/location-area/" + *locationName

	if locationName == nil {
		return RespLocationDetails{}, fmt.Errorf("No location specified")
	}

	if val, ok := c.Cache.Get(&url); ok {
		locationDetails := RespLocationDetails{}
		err := json.Unmarshal(val, &locationDetails)
		if err != nil {
			return RespLocationDetails{}, err
		}

		return locationDetails, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespLocationDetails{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespLocationDetails{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespLocationDetails{}, err
	}

	c.Cache.Add(&url, data)

	locationDetails := RespLocationDetails{}
	err = json.Unmarshal(data, &locationDetails)
	if err != nil {
		return RespLocationDetails{}, err
	}

	return locationDetails, nil

}
