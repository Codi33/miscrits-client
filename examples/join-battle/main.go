package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"time"

	miscrits "github.com/Codi33/miscrits-client/pkg"
	"github.com/heroiclabs/nakama-common/rtapi"
)

type CreateBattleRequestData struct {
	ObjectID int `json:"objectId"`
}

type CreateBattleRequest struct {
	Type    string                  `json:"type"`
	Payload CreateBattleRequestData `json:"payload"`
}

type CreateBattleResponse struct {
	Success bool   `json:"success"`
	Data    string `json:"data"`
}

type CreateBattleResponseData struct {
	MatchID   string `json:"matchId"`
	Timestamp int    `json:"timestamp"`
}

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

	create_battle, err := client.RpcCallId(rpcCtx, "create_battle", CreateBattleRequest{
		Type: "Wild",
		Payload: CreateBattleRequestData{
			ObjectID: 109, // A nearest stone in forest
		},
	})

	/*
		create_battle, err := client.RpcCallId(rpcCtx, "create_battle", map[string]any{
			"payload": map[string]any{
				"type": "Wild",
				"payload": map[string]int{
					"objectId": 109,
				},
			},
		})


		create_battle, err := client.RpcCall(rpcCtx, map[string]any{
			"id": "create_battle",
			"payload": map[string]any{
				"type": "Wild",
				"payload": map[string]int{
					"objectId": 109,
				},
			},
		})
	*/

	var response CreateBattleResponse

	if err := json.Unmarshal([]byte(create_battle.GetRpc().Payload), &response); err != nil {
		panic(err)
	}

	var battle CreateBattleResponseData

	if err := json.Unmarshal([]byte(response.Data), &battle); err != nil {
		panic(err)
	}

	if !response.Success {
		fmt.Println("Failed to create battle", response)
		return
	}

	joined_match, err := client.RpcCall(rpcCtx, &rtapi.Envelope{
		Message: &rtapi.Envelope_MatchJoin{
			MatchJoin: &rtapi.MatchJoin{
				Id: &rtapi.MatchJoin_MatchId{
					MatchId: battle.MatchID,
				},
			},
		},
	})
	if err != nil {
		panic(err)
	}

	fmt.Println("Joined match", joined_match.GetMatch())

	for {
		select {
		case <-interrupt:
			_ = client.Stop()
			fmt.Println("Exit")
			return
		case p := <-client.MatchData:
			fmt.Println("Match data", p)
		}
	}

}
