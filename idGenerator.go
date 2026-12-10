package main

func generateId(links []Link) int64 {
	var maxId int64

	for _, link := range links {
		if link.Id > maxId {
			maxId = link.Id
		}
	}

	return maxId + 1
}
