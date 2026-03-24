package contract

import (
	"fmt"
	"net/http"
	"testing"
	"github.com/pact-foundation/pact-go/v2/provider"
)

func TestProvider(t *testing.T) {
	// 1. เริ่มรัน Provider (Server ตัวจริง)
	go startServer()

	// 2. สร้าง Verifier เพื่อตรวจสอบผล
	verifier := provider.NewVerifier()

	// 3. ตรวจสอบว่า API ของเรายังทำงานตรงตามที่ตกลงไว้ใน Pact ไฟล์หรือไม่
	err := verifier.VerifyProvider(t, provider.VerifyRequest{
		ProviderBaseURL:            "http://localhost:8080",
		PactFiles:                  []string{"./pacts/UserApp-UserService.json"},
		FailIfNoPactsFound:         false, // ข้ามถ้ายังไม่ได้รัน Consumer Test
	})

	if err != nil {
		t.Fatal(err)
	}
}

func startServer() {
	http.HandleFunc("/users/1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"id": 1, "name": "Pallat"}`)
	})
	http.ListenAndServe(":8080", nil)
}
