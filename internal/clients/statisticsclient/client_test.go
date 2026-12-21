package statisticsclient

import "testing"

func TestNewClient(t *testing.T) {
	client, err := New("localhost:50052")
	if err != nil {
		t.Fatalf(
			"не удалось создать gRPC-клиент: %v",
			err,
		)
	}

	if client == nil {
		t.Fatal("клиент не должен быть nil")
	}

	defer func() {
		if err := client.Close(); err != nil {
			t.Errorf(
				"ошибка закрытия соединения: %v",
				err,
			)
		}
	}()

	if client.conn == nil {
		t.Error("соединение не создано")
	}

	if client.client == nil {
		t.Error("gRPC-клиент не создан")
	}
}

func TestNewClientInvalidAddress(t *testing.T) {
	tests := []struct {
		name    string
		address string
	}{
		{
			name:    "Пустой адрес",
			address: "",
		},
		{
			name:    "Адрес из пробелов",
			address: "    ",
		},
		{
			name:    "Адрес из символов табуляции",
			address: "\t\t",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, err := New(test.address)

			if err == nil {
				t.Fatal("ожидалась ошибка")
			}

			if client != nil {
				t.Error("клиент должен быть nil")
			}
		})
	}
}

func TestNewClientWithSpaces(t *testing.T) {
	client, err := New("  localhost:50052  ")
	if err != nil {
		t.Fatalf(
			"не удалось создать клиента: %v",
			err,
		)
	}

	defer client.Close()

	if client.conn.Target() != "localhost:50052" {
		t.Errorf(
			"некорректный адрес: %s",
			client.conn.Target(),
		)
	}
}
