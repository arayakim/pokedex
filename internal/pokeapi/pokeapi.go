package pokeapi
import (
    "encoding/json"
    "net/http"
)

type LocationAreasResponse struct {
    Count    int     `json:"count"`
    Next     *string `json:"next"`
    Previous *string `json:"previous"`
    Results  []struct {
        Name string `json:"name"`
        URL  string `json:"url"`
    } `json:"results"`
}

func GetLocationAreas(url string) (LocationAreasResponse, error) {
    res, err := http.Get(url)
    if err != nil {
        return LocationAreasResponse{}, err
    }
    defer res.Body.Close()

    data := LocationAreasResponse{}
    err = json.NewDecoder(res.Body).Decode(&data)
    if err != nil {
        return LocationAreasResponse{}, err
    }

    return data, nil
}
