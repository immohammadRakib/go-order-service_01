package invoice

import (
	"fmt"
	"log"
	"go-order-service_01/types"
	"github.com/jung-kurt/gofpdf"
)

func GenerateInvoicePDF(ord types.OrderPayload) string {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)

	// হেডার
	pdf.Cell(40, 10, "INVOICE")
	pdf.Ln(12)

	// ইনভয়েস ডিটেইলস
	pdf.SetFont("Arial", "", 12)
	pdf.Cell(40, 10, fmt.Sprintf("Order ID: %s", ord.OrderID))
	pdf.Ln(8)
	pdf.Cell(40, 10, fmt.Sprintf("Customer ID: %s", ord.CustomerID))
	pdf.Ln(8)
	pdf.Cell(40, 10, fmt.Sprintf("Amount: %.2f TK", ord.Amount))
	pdf.Ln(8)
	pdf.Cell(40, 10, fmt.Sprintf("Status: PAID"))

	// ফাইল সেভ করা
	fileName := fmt.Sprintf("invoice_%s.pdf", ord.OrderID)
	err := pdf.OutputFileAndClose(fileName)
	if err != nil {
		log.Printf("❌ Failed to generate PDF: %v", err)
		return ""
	}

	fmt.Printf("✅ PDF Generated: %s\n", fileName)
	return fileName
}
