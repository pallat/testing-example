package payment

import (
	"testing"
)

func FuzzProcessTransaction(f *testing.F) {
	// Seed corpus with multiple types: (int, string)
	f.Add(100, "SALE10")
	f.Add(2000, "FREE")
	f.Add(-5, "INVALID")

	f.Fuzz(func(t *testing.T, amount int, promoCode string) {
		// รันโค้ดด้วยข้อมูลที่สุ่มมา
		isProcessed := ProcessTransaction(amount, promoCode)

		// กฎทางธุรกิจ (Business Rules) ที่ต้องการตรวจสอบ:
		
		// 1. ถ้าจำนวนเงินน้อยกว่าหรือเท่ากับ 0 ต้องรันไม่ผ่านเสมอ
		if amount <= 0 && isProcessed {
			t.Errorf("Validation failed: amount %d was processed but should be rejected", amount)
		}

		// 2. กฎด้านความปลอดภัย: ห้ามใช้โปรโมชั่น "FREE" กับยอดใช้จ่ายที่สูงเกินไป (เช่น เกิน 500 บาท)
		// เพื่อดูว่า Fuzzer จะหาวิธีเลี่ยงโปรแกรมของเราได้ไหม
		if promoCode == "FREE" && amount > 500 && isProcessed {
			t.Errorf("Security Flaw found! Promo 'FREE' was applied to high amount: %d", amount)
		}
	})
}
