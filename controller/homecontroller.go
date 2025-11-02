package controller

import (
	"fmt"
	"net/http"
)

func Welcome(res http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(res, "Welcome to Go API Basic!")
}
