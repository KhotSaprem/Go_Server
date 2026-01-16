package main

import (
	"fmt"
	"log"
	"net/http"
)

// FormHandler
func formHandler(w http.ResponseWriter, r *http.Request) {
	//if error in parsing form
	if err := r.ParseForm(); err != nil {
		fmt.Fprintf(w, "ParseForm() err: %v", err)
		return
	}

	//print if post request is successful.
	fmt.Fprintf(w, "POST request successful\n")
	//fetch name and address from the form
	name := r.FormValue("name")
	address := r.FormValue("address")
	//display as is on the form gateway.
	fmt.Fprintf(w, "Name = %s\n", name)
	fmt.Fprintf(w, "Address = %s\n", address)
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/hello" {
		http.Error(w, "404 not found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Method is not supported", http.StatusNotFound)
		return
	}
	fmt.Fprintf(w, "Hello!\n")
}

func main() {
	fileServer := http.FileServer(http.Dir("./static"))               //we want to check out the static folder
	http.Handle("/static/", http.StripPrefix("/static/", fileServer)) //handle the static route (fix for the form.html not working,put a suffix.)
	http.Handle("/", fileServer)                                      // handle the root route
	http.HandleFunc("/form", formHandler)                             // handle the form route
	http.HandleFunc("/hello", helloHandler)                           //handle the hello function route.

	fmt.Printf("Starting server on :8080\n")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}

}
