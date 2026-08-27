// Package area implements the backend contract used by the areaManage page.
package area

// Place is the flat area record returned to the frontend. The Vue page converts
// this list into a tree with placeId and pid, so the backend must not pre-nest it.
type Place struct {
	PlaceID        string  `json:"placeId"`
	PID            *string `json:"pid"`
	Name           string  `json:"name"`
	MainPage       int     `json:"mainPage"`
	KeyPlace       int     `json:"keyPlace"`
	AreaCoordinate *string `json:"areaCoordinate"`
	ConfigFile     *string `json:"configFile"`
	CreateTime     *string `json:"createTime"`
}

// PlaceInput matches both the add and edit form payload already used by Vue.
// Pointer flags allow omitted switches to be normalized to zero by the backend.
type PlaceInput struct {
	PlaceID        string  `json:"placeId"`
	PID            *string `json:"pid"`
	Name           string  `json:"name" binding:"required"`
	MainPage       *int    `json:"mainPage"`
	KeyPlace       *int    `json:"keyPlace"`
	AreaCoordinate *string `json:"areaCoordinate"`
	ConfigFile     *string `json:"configFile"`
}
