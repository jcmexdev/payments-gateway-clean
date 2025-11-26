package main

import "github.com/jcmexdev/payment-gateway-clean/internal/bank/application"

func main() {
	app := application.New()
	app.Run()
}
