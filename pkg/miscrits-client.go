package miscritsclient

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/heroiclabs/nakama-common/api"
	"github.com/heroiclabs/nakama-common/rtapi"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

const (
	BASE_URL   = "https://worldofmiscrits.com"
	SERVER_KEY = "a1c737cc188f54ab3658ba5da0e12ee5"
	WS_URL     = "67.213.121.59:7350"
)

type MiscritsClient struct {
	httpClient *http.Client
	session    api.Session
	ws         *websocket.Conn

	mu sync.Mutex

	requests map[string]chan *rtapi.Envelope

	cid atomic.Uint64

	ctx    context.Context
	cancel context.CancelFunc

	StreamPresence chan *rtapi.StreamPresenceEvent
	MatchData      chan *rtapi.MatchData
}

func New() *MiscritsClient {
	ctx, cancel := context.WithCancel(context.Background())

	return &MiscritsClient{
		httpClient: &http.Client{Timeout: time.Second * 10},
		requests:   make(map[string]chan *rtapi.Envelope),
		ctx:        ctx,
		cancel:     cancel,

		StreamPresence: make(chan *rtapi.StreamPresenceEvent, 64),
		MatchData:      make(chan *rtapi.MatchData, 64),
	}
}

func (c *MiscritsClient) AuthenticateEmail(username string, password string) error {
	account := &api.AccountEmail{
		Email:    "",
		Password: password,
	}

	body, err := protojson.Marshal(account)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(
		http.MethodPost,
		BASE_URL+"/v2/account/authenticate/email",
		bytes.NewBuffer(body),
	)
	if err != nil {
		return err
	}

	q := req.URL.Query()
	q.Add("create", "false")
	q.Add("username", username)
	req.URL.RawQuery = q.Encode()

	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("User-Agent", "GodotEngine/4.4.1.stable.official (Windows)")

	auth := url.UserPassword(SERVER_KEY, "")
	req.Header.Add("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(auth.String())))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Error, status code: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	return protojson.Unmarshal(data, &c.session)
}

func (c *MiscritsClient) Start() error {
	if c.session.Token == "" {
		return fmt.Errorf("Session token is empty, authenticate first")
	}

	u := url.URL{
		Scheme:   "ws",
		Host:     WS_URL,
		Path:     "/ws",
		RawQuery: fmt.Sprintf("lang=en&status=true&token=%s&format=protobuf", c.session.Token),
	}

	wsConn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return err
	}

	c.ws = wsConn
	go c.readLoop()
	return nil
}

func (c *MiscritsClient) readLoop() {
	for {
		select {
		case <-c.ctx.Done():
			return
		default:
			_, data, err := c.ws.ReadMessage()
			if err != nil {
				return
			}

			var env rtapi.Envelope
			if err := proto.Unmarshal(data, &env); err != nil {
				continue
			}

			if env.Cid != "" {
				c.handleRPC(&env)
				continue
			}

			c.dispatch(&env)
		}
	}
}

func (c *MiscritsClient) dispatch(env *rtapi.Envelope) {
	switch env.Message.(type) {
	case *rtapi.Envelope_StreamPresenceEvent:
		c.StreamPresence <- env.GetStreamPresenceEvent()
	case *rtapi.Envelope_MatchData:
		c.MatchData <- env.GetMatchData()
	default:
	}
}

func (c *MiscritsClient) handleRPC(env *rtapi.Envelope) {
	c.mu.Lock()
	ch, ok := c.requests[env.Cid]
	if ok {
		delete(c.requests, env.Cid)
		ch <- env
		close(ch)
	}
	c.mu.Unlock()
}

func (c *MiscritsClient) RpcCall(ctx context.Context, req any) (*rtapi.Envelope, error) {
	switch v := req.(type) {
	case *rtapi.Envelope:
		// TODO: refactor the code
		return c.rpcCall(ctx, "123", v)
	default:
		return c.RpcCallId(ctx, "", req)
	}
}

func (c *MiscritsClient) RpcCallId(ctx context.Context, rpcID string, req any) (*rtapi.Envelope, error) {
	var env *rtapi.Envelope

	switch r := req.(type) {

	case *rtapi.Envelope:
		env = r

	case *api.Rpc:
		id := r.Id
		if id == "" {
			id = rpcID
		}

		env = &rtapi.Envelope{
			Message: &rtapi.Envelope_Rpc{
				Rpc: r,
			},
		}

	case map[string]any:
		id := rpcID
		v, ok := r["id"].(string)
		if ok {
			id = v
		}

		var payload string
		if p, exists := r["payload"]; exists && p != nil {
			b, err := json.Marshal(p)
			if err != nil {
				return nil, fmt.Errorf("payload marshal failed")
			}
			payload = string(b)
		}

		env = &rtapi.Envelope{
			Message: &rtapi.Envelope_Rpc{
				Rpc: &api.Rpc{
					Id:      id,
					Payload: payload,
				},
			},
		}

	case nil:
		env = &rtapi.Envelope{
			Message: &rtapi.Envelope_Rpc{
				Rpc: &api.Rpc{
					Id: rpcID,
				},
			},
		}

	default:
		b, err := json.Marshal(r)
		if err != nil {
			return nil, fmt.Errorf("rpc payload marshal failed: %w", err)
		}

		env = &rtapi.Envelope{
			Message: &rtapi.Envelope_Rpc{
				Rpc: &api.Rpc{
					Id:      rpcID,
					Payload: string(b),
				},
			},
		}
	}

	return c.rpcCall(ctx, env.GetRpc().Id, env)
}

func (c *MiscritsClient) rpcCall(ctx context.Context, rpcID string, req *rtapi.Envelope) (*rtapi.Envelope, error) {
	if c.ws == nil {
		return nil, fmt.Errorf("Websocket not connected")
	}
	if rpcID == "" {
		return nil, fmt.Errorf("rpc request must have id")
	}

	cid := strconv.FormatUint(c.cid.Add(1), 10)

	env := req
	env.Cid = cid

	ch := make(chan *rtapi.Envelope, 1)

	c.mu.Lock()
	c.requests[cid] = ch
	c.mu.Unlock()

	if err := c.write(env); err != nil {
		return nil, err
	}

	select {
	case resp := <-ch:
		return resp, nil
	case <-ctx.Done():
		c.mu.Lock()
		delete(c.requests, cid)
		c.mu.Unlock()
		return nil, ctx.Err()
	}
}

func (c *MiscritsClient) Stop() error {
	c.cancel()

	return c.ws.Close()
}

func (c *MiscritsClient) write(message *rtapi.Envelope) error {
	data, err := proto.Marshal(message)
	if err != nil {
		return err
	}

	return c.ws.WriteMessage(websocket.BinaryMessage, data)
}
