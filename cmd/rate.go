package cmd
import (
	"fmt"
    "encoding/json"
    "io"
    "log"
    "net/http"
    "time"
	"os"
    "github.com/spf13/cobra"
)

// ApiResponse struct
type ApiResponse struct {
    Success   bool               `json:"success"`
    Terms     string             `json:"terms"`
    Privacy   string             `json:"privacy"`
    Timestamp int64              `json:"timestamp"`
    Source    string             `json:"source"`
    Quotes    map[string]float64 `json:"quotes"`
}

var rateCmd = &cobra.Command{
    Use:   "rate",
    Short: "Fetches the real-time USD to NGN exchange rate",
    Long:  `Fetches and displays the current exchange rate from US Dollars (USD) to Nigerian Naira (NGN) using the exchangerate.host API.`,
    Run: func(cmd *cobra.Command, args []string) {
        getRate()
    },
}

func init() {
    rootCmd.AddCommand(rateCmd)
}

func getRate() {

    // api details

	apiKey := os.Getenv("EXCHANGE_RATE_API_KEY") 
    if apiKey == "" {
        log.Fatal("The EXCHANGE_RATE_API_KEY environment variable is not set.")
    }

    url := fmt.Sprintf("https://api.exchangerate.host/live?access_key=%s&currencies=NGN", apiKey)
    client := &http.Client{Timeout: 10 * time.Second}

    // Make the GET request to the API
    resp, err := client.Get(url)
    if err != nil {
        log.Fatalf("Error making request: %v", err)
    }
    defer resp.Body.Close()

    // Read the response body
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        log.Fatalf("Error reading response: %v", err)
    }

    // Parse the JSON response into the ApiResponse struct
    var data ApiResponse
    err = json.Unmarshal(body, &data)
    if err != nil {
        log.Fatalf("Error decoding JSON: %v", err)
    }

    // Check if the API request was successful
    if !data.Success {
        log.Fatal("API request failed. Please check your API key and plan limitations.")
    }

	usdToNgn, exists := data.Quotes["USDNGN"]
    if !exists {
        log.Fatal("USD to NGN rate not found in the API response.")
    }

    updateTime := time.Unix(data.Timestamp, 0).Format("2006-01-02 15:04:05 MST")

    fmt.Printf(" Exchange Rate (Updated: %s):\n", updateTime)
    fmt.Printf("   1 USD = %.2f NGN\n", usdToNgn)
}