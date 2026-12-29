package queryclient

import "google.golang.org/grpc"

func NewWithConn(target string, conn *grpc.ClientConn, token string, tenantID int64) *Client {
	return &Client{target: target, token: token, tenantID: tenantID, conn: conn}
}
