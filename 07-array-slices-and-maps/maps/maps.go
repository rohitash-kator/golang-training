package main

import "fmt"

func main() {
	var profiles map[string]string
	profiles = map[string]string{
		"GitHub":   "https://www.github.com/itsrkator",
		"LinkedIn": "https://www.linkedin.com/in/itsrkator",
	}
	profiles["Instagram"] = "https://www.instagram.com/intact.infinity"

	fmt.Println(profiles)

	websites := map[string]string{
		"Google":              "https://www.google.com",
		"GitHub":              "https://www.github.com",
		"Amazon Web Services": "https://aws.amazon.com",
	}

	fmt.Println(websites)
}
