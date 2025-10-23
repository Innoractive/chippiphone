// Parameters for `google.Nearby` function. Adopting Option Pattern.
package nearby

// Ref: https://bit.ly/4qptnfu
//
//	`{
//	  "includedTypes": ["cafe", "cafeteria", "coffee_shop", "hamburger_restaurant", "ice_cream_shop", "juice_shop", "tea_house", "restaurant"],
//	  "maxResultCount": %d,
//	  "locationRestriction": {
//	    "circle": {
//	      "center": {
//	        "latitude": %f,
//	        "longitude": %f},
//	      "radius": %f
//	    }
//	  }
//	}`
type NearbyParameters struct {
	IncludedTypes       []string            `json:"includedTypes"`
	MaxResultCount      int                 `json:"maxResultCount"`
	LocationRestriction LocationRestriction `json:"locationRestriction"`

	// Not part of the JSON request body.
	ApiKey string `json:"-"`
}

type LocationRestriction struct {
	Circle Circle `json:"circle"`
}

type Circle struct {
	Center Center  `json:"center"`
	Radius float64 `json:"radius"`
}

type Center struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Param func(*NearbyParameters)

func ParamApiKey(apiKey string) Param {
	return func(p *NearbyParameters) {
		p.ApiKey = apiKey
	}
}

func ParamIncludedTypes(includedTypes []string) Param {
	return func(p *NearbyParameters) {
		p.IncludedTypes = includedTypes
	}
}

func ParamMaxResultCount(maxResultCount int) Param {
	return func(p *NearbyParameters) {
		p.MaxResultCount = maxResultCount
	}
}

func ParamLatLng(latitude float64, longitude float64) Param {
	return func(p *NearbyParameters) {
		p.LocationRestriction.Circle.Center.Latitude = latitude
		p.LocationRestriction.Circle.Center.Longitude = longitude
	}
}

func ParamLocationRestriction(latitude float64, longitude float64, radius float64) Param {
	return func(p *NearbyParameters) {
		p.LocationRestriction.Circle.Center.Latitude = latitude
		p.LocationRestriction.Circle.Center.Longitude = longitude
		p.LocationRestriction.Circle.Radius = radius
	}
}
