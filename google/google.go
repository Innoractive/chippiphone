// Execute Google APIs
package google

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/Innoractive/chippiphone/google/geocode"
	"github.com/Innoractive/chippiphone/google/nearby"

	"github.com/gofiber/fiber/v2/log"
)

func Nearby(params ...nearby.Param) ([]nearby.Place, error) {
	// Prepare parameters
	nearbyParams := nearby.NearbyParameters{
		ApiKey:         "",
		MaxResultCount: 20,
		IncludedTypes:  []string{},
		LocationRestriction: nearby.LocationRestriction{
			Circle: nearby.Circle{
				Center: nearby.Center{
					Latitude:  3.1385026,
					Longitude: 101.604416,
				},
				Radius: 500.0,
			},
		},
	}
	for _, param := range params {
		param(&nearbyParams)
	}

	// Prepare API Request
	jsonPayload, err := json.Marshal(nearbyParams)
	if err != nil {
		log.Errorf("Error marshaling NearbyParameters: %v", err)
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, "https://places.googleapis.com/v1/places:searchNearby", bytes.NewBuffer(jsonPayload))
	if err != nil {
		log.Errorf("Error making Nearby request: %v", err)
		return nil, err
	}

	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("X-Goog-Api-Key", nearbyParams.ApiKey)
	// Ref: https://bit.ly/41kE7QA
	req.Header.Add("X-Goog-FieldMask", "places.displayName,places.formattedAddress,places.id,places.location,places.internationalPhoneNumber,places.googleMapsUri")

	// Create an HTTP client and send the request.
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Errorf("Error sending Nearby request: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	// Read the response body.
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Errorf("Error reading Nearby response body: %v", err)
		return nil, err
	}

	var nearbyResponse nearby.NearbyResponse
	err = json.Unmarshal(body, &nearbyResponse)
	if err != nil {
		log.Errorf("Failed to unmarshal Nearby JSON: %v", err)
		return nil, err
	}
	if len(nearbyResponse.Places) == 0 {
		log.Warnf("No business found for %v, %v", nearbyParams.LocationRestriction.Circle.Center.Latitude, nearbyParams.LocationRestriction.Circle.Center.Longitude)
	}

	return nearbyResponse.Places, nil
}

// Convert address string to lat/lon using [Geocoding API](https://bit.ly/43e5bDP).
// *Restricted* to Malaysia only.
func Geocode(address string, apiKey string) ([]geocode.Address, error) {
	getUrl := "https://maps.googleapis.com/maps/api/geocode/json"

	queryParams := url.Values{}
	queryParams.Add("key", apiKey)
	queryParams.Add("address", address)
	queryParams.Add("components", "country:MY")

	resp, err := http.Get(getUrl + "?" + queryParams.Encode())
	if err != nil {
		log.Errorf("Error making Geocode request: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Errorf("Error reading Geocode response body: %v", err)
		return nil, err
	}

	var geocodeResponse geocode.GeocodeResponse
	err = json.Unmarshal(body, &geocodeResponse)
	if err != nil {
		log.Errorf("Failed to unmarshal Geocode JSON: %v", err)
		return nil, err
	}

	if geocodeResponse.Status != "OK" {
		return nil, fmt.Errorf("Geocode API request failed: %s", geocodeResponse.Status)
	}

	return geocodeResponse.Results, nil
}
