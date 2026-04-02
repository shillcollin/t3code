package client

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pingdotgg/t3code-vango/internal/domain"
)

type RpcRequest struct {
	Service string      `json:"service"`
	Method  string      `json:"method"`
	Input   interface{} `json:"input,omitempty"`
	Id      int         `json:"id"`
}

type RpcResponse struct {
	Id     int             `json:"id"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  interface{}     `json:"error,omitempty"`
}

type WsClient struct {
	conn         *websocket.Conn
	mu           sync.Mutex
	requestIdx   int
	pending      map[int]chan RpcResponse
	eventSubs    map[int]func(domain.OrchestrationEvent)
	nextSubId    int
	ctx          context.Context
	cancel       context.CancelFunc
}

var SharedClient *WsClient
var connectErr error
var connectOnce sync.Once
var initDone chan struct{}

func init() {
	initDone = make(chan struct{})
	go func() {
		defer close(initDone)
		SharedClient, connectErr = newWsClient()
	}()
}

func GetSharedClientCtx(ctx context.Context) (*WsClient, error) {
	select {
	case <-initDone:
		if connectErr != nil {
			return nil, connectErr
		}
		return SharedClient, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// GetSharedClient returns immediately. It will return nil, nil if it hasn't connected yet.
func GetSharedClient() (*WsClient, error) {
	select {
	case <-initDone:
		return SharedClient, connectErr
	default:
		return nil, nil // not connected yet
	}
}

func newWsClient() (*WsClient, error) {
	url := "ws://localhost:3773/ws"
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to dial ws: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	client := &WsClient{
		conn:      conn,
		pending:   make(map[int]chan RpcResponse),
		eventSubs: make(map[int]func(domain.OrchestrationEvent)),
		ctx:       ctx,
		cancel:    cancel,
	}

	go client.readLoop()

	err = client.dispatchWithoutResponse("orchestration", "onDomainEvent", nil)
	if err != nil {
		log.Printf("failed to subscribe to events: %v", err)
	}

	return client, nil
}

func (c *WsClient) Close() {
	c.cancel()
	if c.conn != nil {
		c.conn.Close()
	}
}

func (c *WsClient) readLoop() {
	for {
		select {
		case <-c.ctx.Done():
			return
		default:
			c.conn.SetReadDeadline(time.Now().Add(time.Second * 5))
			var resp RpcResponse
			err := c.conn.ReadJSON(&resp)
			if err != nil {
				if websocket.IsUnexpectedCloseError(err) {
					log.Printf("WS read error: %v", err)
					return
				}
				continue
			}

			c.mu.Lock()
			if ch, ok := c.pending[resp.Id]; ok {
				ch <- resp
				delete(c.pending, resp.Id)
				c.mu.Unlock()
				continue
			}

			subs := make([]func(domain.OrchestrationEvent), 0, len(c.eventSubs))
			for _, sub := range c.eventSubs {
				subs = append(subs, sub)
			}
			c.mu.Unlock()

			if len(resp.Result) > 0 {
				var event domain.OrchestrationEvent
				if err := json.Unmarshal(resp.Result, &event); err == nil {
					for _, sub := range subs {
						sub(event)
					}
				}
			}
		}
	}
}

func (c *WsClient) doCall(ctx context.Context, service, method string, input interface{}) (RpcResponse, error) {
	c.mu.Lock()
	c.requestIdx++
	reqId := c.requestIdx
	ch := make(chan RpcResponse, 1)
	c.pending[reqId] = ch
	req := RpcRequest{
		Service: service,
		Method:  method,
		Input:   input,
		Id:      reqId,
	}
	err := c.conn.WriteJSON(req)
	c.mu.Unlock()

	if err != nil {
		c.mu.Lock()
		delete(c.pending, reqId)
		c.mu.Unlock()
		return RpcResponse{}, err
	}

	select {
	case <-c.ctx.Done():
		return RpcResponse{}, fmt.Errorf("client closed")
	case <-ctx.Done():
		return RpcResponse{}, ctx.Err()
	case <-time.After(10 * time.Second):
		c.mu.Lock()
		delete(c.pending, reqId)
		c.mu.Unlock()
		return RpcResponse{}, fmt.Errorf("timeout waiting for RPC response")
	case resp := <-ch:
		return resp, nil
	}
}

func (c *WsClient) dispatchWithoutResponse(service, method string, input interface{}) error {
	c.mu.Lock()
	c.requestIdx++
	reqId := c.requestIdx
	req := RpcRequest{
		Service: service,
		Method:  method,
		Input:   input,
		Id:      reqId,
	}
	err := c.conn.WriteJSON(req)
	c.mu.Unlock()
	return err
}

func (c *WsClient) GetSnapshot(ctx context.Context) (*domain.OrchestrationReadModel, error) {
	resp, err := c.doCall(ctx, "orchestration", "getSnapshot", nil)
	if err != nil {
		return nil, err
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("rpc error: %v", resp.Error)
	}

	var snapshot domain.OrchestrationReadModel
	if err := json.Unmarshal(resp.Result, &snapshot); err != nil {
		return nil, err
	}

	return &snapshot, nil
}

func (c *WsClient) DispatchCommand(ctx context.Context, cmd interface{}) error {
	resp, err := c.doCall(ctx, "orchestration", "dispatchCommand", cmd)
	if err != nil {
		return err
	}
	if resp.Error != nil {
		return fmt.Errorf("rpc error: %v", resp.Error)
	}
	return nil
}

type EventStream struct {
	client *WsClient
}

func (e *EventStream) Subscribe(fn func(domain.OrchestrationEvent)) func() {
	e.client.mu.Lock()
	e.client.nextSubId++
	id := e.client.nextSubId
	e.client.eventSubs[id] = fn
	e.client.mu.Unlock()

	return func() {
		e.client.mu.Lock()
		delete(e.client.eventSubs, id)
		e.client.mu.Unlock()
	}
}

func (c *WsClient) SubscribeEvents(ctx context.Context) (*EventStream, error) {
	return &EventStream{client: c}, nil
}

func GenerateId(prefix string) string {
	b := make([]byte, 8)
	rand.Read(b)
	return prefix + hex.EncodeToString(b)
}
