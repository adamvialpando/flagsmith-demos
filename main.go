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

// The HTML for our simple web page is embedded here.
// It uses Go's template syntax to conditionally render elements.
const htmlTemplate = `
<!DOCTYPE html>
<html lang="en" class="{{if .DarkModeEnabled}}dark{{end}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Cosmic Coffee Co.</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <script>
        tailwind.config = {
            darkMode: 'class',
        }
    </script>
</head>
<body class="bg-gray-100 dark:bg-gray-900 text-gray-900 dark:text-gray-100 font-sans transition-colors duration-500">

    <div class="container mx-auto px-4 py-8">
        
        {{if .ShowSaleBanner}}
        <div class="bg-green-500 text-white text-center p-4 rounded-lg shadow-lg mb-6">
            <p class="text-2xl font-bold">🎉 Special Offer! Get {{.DiscountPercentage}} off all coffee this week! 🎉</p>
        </div>
        {{end}}

        {{if .ShowBetaBanner}}
        <div class="bg-purple-600 text-white text-center p-3 rounded-lg shadow-md mb-6">
            <p class="text-xl font-semibold">🚀 You are a Beta Tester! Thanks for helping us improve. 🚀</p>
        </div>
        {{end}}

        <header class="text-center mb-8">
            <h1 class="text-5xl font-bold text-indigo-600 dark:text-indigo-400">Cosmic Coffee Co.</h1>
            <p class="text-xl text-gray-600 dark:text-gray-400 mt-2">The best coffee in the galaxy!</p>
        </header>

        <main class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-8">
            <div class="bg-white dark:bg-gray-800 rounded-lg shadow-md p-6">
                <h2 class="text-2xl font-bold mb-2">Nebula Nectar</h2>
                <p class="text-gray-700 dark:text-gray-300">A dark roast with hints of chocolate and cosmic dust.</p>
            </div>
            <div class="bg-white dark:bg-gray-800 rounded-lg shadow-md p-6">
                <h2 class="text-2xl font-bold mb-2">Galaxy Grind</h2>
                <p class="text-gray-700 dark:text-gray-300">A medium roast with a smooth, balanced flavor profile.</p>
            </div>
            <div class="bg-white dark:bg-gray-800 rounded-lg shadow-md p-6">
                <h2 class="text-2xl font-bold mb-2">Supernova Sips</h2>
                <p class="text-gray-700 dark:text-gray-300">An explosive espresso blend that will kickstart your day.</p>
            </div>
        </main>

        <footer class="text-center mt-12 text-gray-500 dark:text-gray-400">
            <p>&copy; 2025 Cosmic Coffee Co.</p>
            {{if .IsBetaTester}}
                <p class="mt-2">Try toggling the 'dark_mode' and 'sale_banner' flags in Flagsmith!</p>
            {{else}}
                 <p class="mt-2">To see the beta banner, add <code>?user=beta_tester</code> to the URL.</p>
            {{end}}
        </footer>
    </div>
</body>
</html>
`

func main() {
	// Set up our HTTP handler. We use a closure to give the handler access to the Flagsmith client.
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Parse the HTML template.
		tmpl, err := template.New("index").Parse(htmlTemplate)
		if err != nil {
			http.Error(w, "Failed to parse template", http.StatusInternalServerError)
			return
		}

		// Read a simple user identifier from the query string for demo purposes.
		userID := r.URL.Query().Get("user")

		// Build mock PageData based on the userID.
		data := getMockPageData(userID)

		// Execute the template, passing in the data from Flagsmith.
		w.Header().Set("Content-Type", "text/html")
		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, "Failed to execute template", http.StatusInternalServerError)
		}
	})

	log.Println("Cosmic Coffee Co. server starting on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
