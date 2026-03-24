package fakedata

import (
	"fmt"
	"testing"
	"github.com/brianvoe/gofakeit/v7"
)

func TestUserWithGofakeit(t *testing.T) {
	// วิธีที่ 1: เรียกใช้ทีละฟิลด์ (Manual Generate)
	fmt.Println("\n--- Method 1: Generate individual values ---")
	fmt.Printf("Random Name: %s\n", gofakeit.Name())
	fmt.Printf("Random Email: %s\n", gofakeit.Email())
	fmt.Printf("Random Address: %s\n", gofakeit.Address().Address)
	fmt.Printf("Random Credit Card: %s\n", gofakeit.CreditCardNumber(nil))

	// วิธีที่ 2: ใช้ Struct Tags (Automatic Populate)
	// สะดวกมากเวลาต้องการจำลองข้อมูล Object ขนาดใหญ่
	fmt.Println("\n--- Method 2: Automatic Struct Populate ---")
	var user User
	err := gofakeit.Struct(&user)
	if err != nil {
		t.Fatal(err)
	}
	
	fmt.Println("User struct populated with tags:")
	fmt.Println(user.Info())
	fmt.Printf("Full User Info: %+v\n", user)
}
