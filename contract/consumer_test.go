package contract

import (
	"fmt"
	"testing"
	"github.com/pact-foundation/pact-go/v2/consumer"
	"github.com/pact-foundation/pact-go/v2/matchers"
)

func TestUserClient_GetUser(t *testing.T) {
	// 1. สร้าง Consumer Pact โดยใช้ V4 DSL
	mockProvider, err := consumer.NewV4Pact(consumer.MockHTTPProviderConfig{
		Consumer: "UserApp",
		Provider: "UserService",
	})
	if err != nil {
		t.Fatal(err)
	}

	// 2. กำหนดสัญญา (Contract)
	err = mockProvider.
		AddInteraction().
		Given("User with ID 1 exists").
		UponReceiving("A request for User with ID 1").
		WithRequest(consumer.Method("GET"), "/users/1").
		WillRespondWith(200, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", matchers.S("application/json")).
			  JSONBody(map[string]interface{}{
				"id":   1,
				"name": "Pallat",
			})
		}).
		ExecuteTest(t, func(config consumer.MockServerConfig) error {
			// 3. รันเทสจริงผ่าน Mock Server ของ Pact
			// หมุายเหตุ: v2 MockServerConfig ใช้ Host/Port แทน BaseURL
			baseURL := fmt.Sprintf("http://%s:%d", config.Host, config.Port)
			client := &UserClient{BaseURL: baseURL}
			user, err := client.GetUser(1)
			if err != nil {
				return err
			}

			if user.Name != "Pallat" {
				return fmt.Errorf("expected name Pallat, got %s", user.Name)
			}
			return nil
		})

	if err != nil {
		t.Fatal(err)
	}
}
