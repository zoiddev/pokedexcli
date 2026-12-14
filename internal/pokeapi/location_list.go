package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *Client) ListLocations(pageURL *string) (LocationAreaList, error) {
	url := baseURL + "/location-area/"
	if pageURL != nil {
		url = *pageURL
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return LocationAreaList{}, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return LocationAreaList{}, fmt.Errorf("unexpected status: %s", res.Status)
	}

	var locations LocationAreaList
	if err := json.NewDecoder(res.Body).Decode(&locations); err != nil {
		return LocationAreaList{}, err
	}
	return locations, nil
}