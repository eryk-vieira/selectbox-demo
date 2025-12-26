package main

import (
	"net/http"
	pages "templ-test/pages"
	components "templ-test/shared/select"

	"github.com/go-chi/chi/v5"
)

func main() {
	router := chi.NewRouter()

	// Static files (without NoCache middleware)
	router.Handle("/assets/*", http.StripPrefix("/assets", http.FileServer(http.Dir("./assets/"))))

	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		pages.Index().Render(r.Context(), w)
	})

	router.Get("/combo/customers", func(w http.ResponseWriter, r *http.Request) {
		// Create the options with a selected value, expecting the UI updates accordinly
		options := components.RenderSelectItems([]components.SelectBoxOption{
			{
				Label:    "Teste 1",
				Value:    "1",
				Selected: true,
			},
			{
				Label: "Teste 2",
				Value: "2",
			},
		})

		options.Render(r.Context(), w)
	})

	http.ListenAndServe(":8080", router)
}
