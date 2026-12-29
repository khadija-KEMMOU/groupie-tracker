package main // part of the main program, same as main.go

import (
	"encoding/json" // to read JSON
	"fmt"           // to create error messages
	"net/http"      // to talk to the API
)

// Artist describes one artist or band from the API.
// Each tag says which JSON name fills the field.
type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"` // link to the picture
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"` // year they started
	FirstAlbum   string   `json:"firstAlbum"`   // date of the first album
	Locations    string   `json:"locations"`    // link to concert places
	ConcertDates string   `json:"concertDates"` // link to concert dates
	Relations    string   `json:"relations"`    // link to places with their dates
}

// fetchArtist gets all artists from the API.
// It returns the list, or an error if something failed.
func fetchArtist() ([]Artist, error) {
	// ask the API for the artists
	resp, err := http.Get("https://groupietrackers.01edu.ai/api/artists")
	if err != nil { // no answer arrived
		return nil, err
	}
	// close the connection when this function ends
	defer resp.Body.Close()

	// an answer arrived, but is it a good one?
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Something went wrong: %d", resp.StatusCode)
	}

	var artists []Artist // empty list to fill
	// read the JSON and put it in the list
	err = json.NewDecoder(resp.Body).Decode(&artists)
	if err != nil { // the JSON couldn't be read
		return nil, err
	}

	return artists, nil // success: the list, and no error
}