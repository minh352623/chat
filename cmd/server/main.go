package main

import "ecom/internal/initialize"

// @securityDefinitions.apiKey bearerToken
// @in header
// @name Authorization
// @description Enter the token with the `Bearer ` prefix, e.g. "Bearer abcde12345"

// @securityDefinitions.basic  BasicAuth
func main() {
	initialize.Run()
}
