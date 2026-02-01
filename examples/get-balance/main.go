package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"time"

	miscrits "github.com/Codi33/miscrits-client/pkg"
)

func main() {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	rpcCtx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	client := miscrits.New()

	if err := client.AuthenticateEmail("your_username", "your_password"); err != nil {
		panic(err)
	}

	if err := client.Start(); err != nil {
		panic(err)
	}

	balance, err := client.RpcCallId(rpcCtx, "get_balance", nil)
	if err != nil {
		panic(err)
	}

	/*
		balance, err := client.RpcCall(rpcCtx, &api.Rpc{
			Id: "get_balance",
		})
	*/

	fmt.Println(balance)

	<-interrupt
	_ = client.Stop()
	fmt.Println("Exit")
}
