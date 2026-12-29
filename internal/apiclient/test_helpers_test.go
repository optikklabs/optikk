package apiclient

import "google.golang.org/grpc"

func NewWithConn(target string, conn *grpc.ClientConn) *Client {
	return &Client{target: target, conn: conn}
}
