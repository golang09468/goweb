package main

import (
	"errors"
	"fmt"
	"net/http"
)

const portNumber = ":8080"

func Home(w http.ResponseWriter, r *http.Request) {
	sum := addValues(10, 20)
	fmt.Fprintf(w, "HOME PAGE, Sum of %d + %d is: %d", 10, 20, sum)
}

func addValues(a, b int) int {
	return a + b
}

func About(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Aboout page")
}

func Devide(w http.ResponseWriter, r *http.Request) {
	f, err := devide(20.0, 0.0)
	if err != nil {
		fmt.Fprintf(w, "%v", err)
		return
	}
	fmt.Fprintf(w, "%f is devided by %f is: %f ", 20.0, 0.0, f)
}

func devide(a, b float32) (float32, error) {
	if b <= 0 {
		err := errors.New("Cannot devide with zero")
		return 0, err
	}
	return a / b, nil
}

func main() {
	http.HandleFunc("/", Home)
	http.HandleFunc("/about", About)
	http.HandleFunc("/devide", Devide)

	fmt.Println("Started the server at: ", portNumber)
	_ = http.ListenAndServe(portNumber, nil)

}
