package main

import "net/url"

func validateUrl(str string) bool {
	val, err := url.ParseRequestURI(str)
	if err != nil {
		return false
	}
	if val.Host == "" || (val.Scheme != "http" && val.Scheme != "https") {
		return false
	}
	return true
}
