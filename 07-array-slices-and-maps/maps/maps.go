package main

import "fmt"

func main() {
	var profiles map[string]string // Declare a map with string keys and string values
	profiles = map[string]string{
		"GitHub":   "https://www.github.com/itsrkator",
		"LinkedIn": "https://www.linkedin.com/in/itsrkator",
	}
	profiles["Instagram"] = "https://www.instagram.com/intact.infinity" // Add a new key-value pair to the map

	fmt.Println(profiles) // Print the map

	websites := map[string]string{
		"Google":               "https://www.google.com",
		"GitHub":               "https://www.github.com",
		"Amazon Web Services":  "https://aws.com",
		"Google Cloud Console": "https://console.cloud.google.com/",
		"Apple":                "https://www.apple.com",
		"Microsoft":            "https://www.microsoft.com",
		"Amazon":               "https://www.amazon.com",
		"Facebook":             "https://www.facebook.com",
		"Twitter":              "https://www.twitter.com",
		"Instagram":            "https://www.instagram.com",
		"LinkedIn":             "https://www.linkedin.com",
		"YouTube":              "https://www.youtube.com",
		"ABC":                  "https://www.invalid.tobedeleted.com",
	}

	fmt.Println(websites)

	websites["Amazon Web Services"] = "https://aws.amazon.com" // Update the value of a key in the map

	fmt.Println(websites["Amazon Web Services"]) // Print the value of a key in the map

	delete(websites, "ABC")

	fmt.Println(websites)

	temperatures := map[string][]float64{ // Declare a map with string keys and a slice of float64 values
		"monday":    {23.5, 24.5, 25.5, 26.5, 27.5, 28.5, 29.5},
		"tuesday":   {24.5, 25.5, 26.5, 27.5, 28.5, 29.5, 30.5},
		"wednesday": {25.5, 26.5, 27.5, 28.5, 29.5, 30.5, 31.5},
		"thursday":  {26.5, 27.5, 28.5, 29.5, 30.5, 31.5, 32.5},
		"friday":    {27.5, 28.5, 29.5, 30.5, 31.5, 32.5, 33.5},
		"saturday":  {28.5, 29.5, 30.5, 31.5, 32.5, 33.5, 34.5},
		"sunday":    {29.5, 30.5, 31.5, 32.5, 33.5, 34.5, 35.5},
	}

	fmt.Println(temperatures)
}
