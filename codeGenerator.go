package main

import (
	"errors"
	"math/big"
	"slices"
	"time"
)

func EncodeBase62(str string) (Link, error) {
	isValid := validateUrl(str)

	if !isValid {
		return Link{}, errors.New("Invalid URL")
	}

	links, err := loadLinks()

	if err != nil {
		return Link{}, err
	}

	exists := slices.ContainsFunc(links, func(link Link) bool {
		return link.OriginalUrl == str
	})

	if exists {
		return Link{}, errors.New("Link already exists")
	}

	generatedId := generateId(links)

	base62Str := big.NewInt(generatedId).Text(62)

	link := Link{
		Id:          generatedId,
		ShortCode:   base62Str,
		OriginalUrl: str,
		CreatedAt:   time.Now(),
		VisitCount:  0,
	}

	links = append(links, link)

	err = saveLinks(links)
	if err != nil {
		return Link{}, err
	}

	return link, nil
}

func DecodeBase62(str string) (int64, bool) {
	n, result := new(big.Int).SetString(str, 62)

	if !result {
		return 0, false
	}

	return n.Int64(), true
}
