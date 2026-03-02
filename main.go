package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	
	"time"

	"github.com/spf13/cobra"
)

var (
	inputFile  string
	outputFile string
	format    string
)

type LedgerEntry struct {
	Date        string  `json:"date"`
	Description string  `json:"description"`
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	DebitCredit string  `json:"debit_credit"`
	Reference   string  `json:"reference"`
}

type SWIFTMt103 struct {
	XMLName     xml.Name `xml:"message"`
	Transaction TransactionType103 `xml:"transaction"`
}

type TransactionType103 struct {
	SenderReference string `xml:"senderReference"`
	Date           string `xml:"valueDate"`
	Currency       string `xml:"currencyCode"`
	Amount         string `xml:"amount"`
	SenderName     string `xml:"senderName"`
	ReceiverName   string `xml:"receiverName"`
}

func main() {
	rootCmd := &cobra.Command{
		Use:   "ledgersync",
		Short: "Ledger synchronization tool",
		Run:   runSync,
	}
	rootCmd.Flags().StringVarP(&inputFile, "input", "i", "", "Input file")
	rootCmd.Flags().StringVarP(&outputFile, "output", "o", "", "Output file")
	rootCmd.Flags().StringVarP(&format, "format", "f", "json", "Output format: json, swift, iso20022")
	rootCmd.Execute()
}

func runSync(cmd *cobra.Command, args []string) {
	fmt.Printf("🔄 LedgerSync v1.0.0\n")
	fmt.Printf("   Input: %s\n", inputFile)
	fmt.Printf("   Output: %s\n", outputFile)
	fmt.Printf("   Format: %s\n\n", format)

	if inputFile == "" {
		fmt.Println("❌ Error: Input file required")
		return
	}

	// Read input
	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("❌ Error reading file: %v\n", err)
		return
	}

	// Detect format and convert
	var entries []LedgerEntry
	
	// Try JSON first
	if err := json.Unmarshal(data, &entries); err == nil {
		fmt.Printf("📄 Detected JSON format: %d entries\n", len(entries))
	} else {
		// Try SWIFT XML
		var mt103 SWIFTMt103
		if err := xml.Unmarshal(data, &mt103); err == nil {
			fmt.Printf("📄 Detected SWIFT format\n")
			entries = convertSWIFTToLedger(mt103)
		} else {
			fmt.Println("❌ Unknown format")
			return
		}
	}

	// Convert to output format
	var output []byte
	switch format {
	case "swift":
		output = convertToSWIFT(entries)
	case "iso20022", "json":
		output, _ = json.MarshalIndent(entries, "", "  ")
	default:
		output, _ = json.MarshalIndent(entries, "", "  ")
	}

	// Write output
	if outputFile != "" {
		os.WriteFile(outputFile, output, 0644)
		fmt.Printf("✅ Written to %s\n", outputFile)
	} else {
		fmt.Println(string(output))
	}
}

func convertSWIFTToLedger(mt103 SWIFTMt103) []LedgerEntry {
	return []LedgerEntry{
		{
			Date:        mt103.Transaction.Date,
			Description: fmt.Sprintf("SWIFT: %s", mt103.Transaction.SenderReference),
			Amount:      0, // Would need parsing
			Currency:    mt103.Transaction.Currency,
			DebitCredit: "credit",
			Reference:   mt103.Transaction.SenderReference,
		},
	}
}

func convertToSWIFT(entries []LedgerEntry) []byte {
	mt103 := SWIFTMt103{
		Transaction: TransactionType103{
			SenderReference: fmt.Sprintf("REF%d", time.Now().Unix()),
			Date:           time.Now().Format("20060102"),
			Currency:       "USD",
			Amount:         "0",
			SenderName:     "SENDER",
			ReceiverName:   "RECEIVER",
		},
	}
	output, _ := xml.MarshalIndent(mt103, "", "  ")
	return output
}
