package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"
)

const path string = "links.json"

type Link struct {
	Id          int64
	ShortCode   string
	OriginalUrl string
	CreatedAt   time.Time
	VisitCount  uint
}

func loadLinks() ([]Link, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []Link{}, nil
		}
		return nil, err
	}

	if len(data) == 0 {
		return []Link{}, nil
	}

	var links []Link

	err = json.Unmarshal(data, &links)
	if err != nil {
		return nil, err
	}

	return links, nil
}

func saveLinks(links []Link) error {
	data, err := json.MarshalIndent(links, "", "  ")

	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

func getLink(shortLink string, increaseVisitCount bool) (Link, error) {
	id, result := DecodeBase62(shortLink)
	if !result {
		return Link{}, errors.New("Unable to resolve link")
	}

	links, err := loadLinks()
	if err != nil {
		return Link{}, err
	}

	for i := 0; i < len(links); i++ {
		if links[i].Id == id {
			if increaseVisitCount {
				links[i].VisitCount++
				err := saveLinks(links)
				if err != nil {
					fmt.Println("Error saving links: ", err)
					return Link{}, err
				}
			}
			return links[i], nil
		}
	}

	return Link{}, errors.New("Link not found")
}

func deleteLink(shortLink string) error {
	id, result := DecodeBase62(shortLink)
	if !result {
		return errors.New("Unable to resolve link")
	}

	links, err := loadLinks()
	if err != nil {
		return err
	}

	for i := 0; i < len(links); i++ {
		if links[i].Id == id {
			links = slices.DeleteFunc(links, func(link Link) bool {
				return link.Id == id
			})
			err := saveLinks(links)
			if err != nil {
				return err
			}
			return nil
		}
	}

	return errors.New("Link not found")
}
