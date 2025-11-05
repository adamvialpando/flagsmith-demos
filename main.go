package main

import (
	"html/template"
	"log"
	"net/http"
)

// PageData holds the information we'll pass to our HTML template.
// The values for these fields will come directly from Flagsmith. In this POC, we mock them.
type PageData struct {
	DarkModeEnabled    bool
	ShowSaleBanner     bool
	DiscountPercentage string
	ShowBetaBanner     bool
	IsBetaTester       bool
}

// getMockPageData returns static, mockable data for the POC.
// You can modify these values or branch on userID to demo different experiences.
func getMockPageData(userID string) PageData {
	// Default experience for anonymous users
	data := PageData{
		DarkModeEnabled:    false,
		ShowSaleBanner:     true,
		DiscountPercentage: "15%",
		ShowBetaBanner:     false,
		IsBetaTester:       false,
	}

	// Example: special experience for a known beta tester
	if userID == "beta_tester" {
		data.DarkModeEnabled = true
		data.ShowSaleBanner = true
		data.DiscountPercentage = "25%"
		data.ShowBetaBanner = true
		data.IsBetaTester = true
	}

	// Add more branches as needed for demos, for example:
	// if userID == "dark_fan" { data.DarkModeEnabled = true }

	return data
}

// Parse the page template from disk once at startup.
var pageTmpl = template.Must(template.ParseFiles("templates/index.html"))

func main() {
	// Set up our HTTP handler. We use a closure to give the handler access to the Flagsmith client.
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Read a simple user identifier from the query string for demo purposes.
		userID := r.URL.Query().Get("user")

		// Build mock PageData based on the userID.
		data := getMockPageData(userID)

		// Execute the template, passing in the data from Flagsmith.
		w.Header().Set("Content-Type", "text/html")
		if err := pageTmpl.Execute(w, data); err != nil {
			http.Error(w, "Failed to execute template", http.StatusInternalServerError)
			return
		}
	})

	log.Println("Cosmic Coffee Co. server starting on http://localhost:8080 (loading template from templates/index.html)")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
