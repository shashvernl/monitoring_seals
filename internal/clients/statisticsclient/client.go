package statisticsclient

import (
	"fmt"
	"strings"

	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_statistics_api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn   *grpc.ClientConn
	client pb.SealStatisticsServiceClient
}

func New(address string) (*Client, error) {
	address = strings.TrimSpace(address)

	if address == "" {
		return nil, fmt.Errorf(
			"не указан адрес сервиса статистики",
		)
	}

	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка создания gRPC-клиента статистики: %w",
			err,
		)
	}

	return &Client{
		conn:   conn,
		client: pb.NewSealStatisticsServiceClient(conn),
	}, nil
}

func (client *Client) Close() error {
	return client.conn.Close()
}
