package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	shortenPtr := flag.String("shorten", "", "Shorten URL")
	resolvePtr := flag.String("resolve", "", "Resolve URL")
	statsPtr := flag.String("stats", "", "Prints code, URL, visit count and creation time")
	deletePtr := flag.String("delete", "", "Delete URL")
	allPtr := flag.Bool("all", false, "Print all URLs")

	flag.Parse()

	if *shortenPtr != "" {
		link, err := EncodeBase62(*shortenPtr)
		if err != nil {
			fmt.Println("Error: ", err)
			os.Exit(1)
		}
		fmt.Println(link.ShortCode)
	}

	if *resolvePtr != "" {
		link, err := getLink(string(*resolvePtr), true)
		if err != nil {
			fmt.Println("Error: ", err)
			os.Exit(1)
		}
		fmt.Println(link.OriginalUrl)
	}

	if *statsPtr != "" {
		link, err := getLink(string(*statsPtr), false)
		if err != nil {
			fmt.Println("Error: ", err)
			os.Exit(1)
		}
		fmt.Println("Short link: ", link.ShortCode)
		fmt.Println("Original URL: ", link.OriginalUrl)
		fmt.Println("Visit count: ", link.VisitCount)
		fmt.Println("Creation date: ", link.CreatedAt.Format(time.DateTime))
	}

	if *deletePtr != "" {
		err := deleteLink(string(*deletePtr))
		if err != nil {
			fmt.Println("Error: ", err)
			os.Exit(1)
		}
	}

	if *allPtr {
		links, err := loadLinks()
		if err != nil {
			fmt.Println("Error: ", err)
			os.Exit(1)
		}
		for i := 0; i < len(links); i++ {
			fmt.Println("Short link: ", links[i].ShortCode)
			fmt.Println("Original URL: ", links[i].OriginalUrl)
			fmt.Println("Visit count: ", links[i].VisitCount)
			fmt.Println("Creation date: ", links[i].CreatedAt.Format(time.DateTime))

			if i != len(links)-1 {
				fmt.Println("")
			}
		}
	}
}
