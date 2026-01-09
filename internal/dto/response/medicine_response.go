package response

import "time"

// MedicineRecognizeResponse OCR识别响应
type MedicineRecognizeResponse struct {
	Name           string     `json:"name"`
	Manufacturer   string     `json:"manufacturer"`
	Spec           string     `json:"spec"`
	ApprovalNumber string     `json:"approval_number"`
	ExpireDate     *time.Time `json:"expire_date"`
	Barcode        string     `json:"barcode"`
	Confidence     float64    `json:"confidence"`
}
