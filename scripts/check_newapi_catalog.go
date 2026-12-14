//go:build ignore

// Run from a compatible New API checkout:
// go run /path/to/model-prices/scripts/check_newapi_catalog.go /path/to/model-prices
// This imports the real billing engine and makes no API or database requests.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/pkg/billingexpr"
)

type priceCase struct {
	Name        string                  `json:"name"`
	Model       string                  `json:"model"`
	Tokens      billingexpr.TokenParams `json:"tokens"`
	Body        json.RawMessage         `json:"body"`
	Usage       map[string]any          `json:"usage"`
	ImageCount  *int                    `json:"image_count"`
	Now         string                  `json:"now"`
	ExpectedUSD float64                 `json:"expected_usd"`
}

func readJSON(path string, value any) {
	data, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(data, value)
	}
	if err != nil {
		panic(err)
	}
}

func main() {
	if len(os.Args) != 2 {
		panic("usage: check_newapi_catalog.go /path/to/model-prices")
	}
	root := os.Args[1]
	var catalog struct {
		Data struct {
			Expressions map[string]string `json:"billing_expr"`
		} `json:"data"`
	}
	readJSON(filepath.Join(root, "newapi-pricing.json"), &catalog)
	if len(catalog.Data.Expressions) == 0 {
		panic("empty pricing catalog")
	}
	models := make([]string, 0, len(catalog.Data.Expressions))
	for model := range catalog.Data.Expressions {
		models = append(models, model)
	}
	sort.Strings(models)
	for _, model := range models {
		if _, err := billingexpr.CompileFromCache(catalog.Data.Expressions[model]); err != nil {
			panic(fmt.Errorf("compile %s: %w", model, err))
		}
	}
	var cases []priceCase
	readJSON(filepath.Join(root, "scripts", "pricing_cases.json"), &cases)
	if len(cases) == 0 {
		panic("empty pricing cases")
	}
	for _, tc := range cases {
		expression, ok := catalog.Data.Expressions[tc.Model]
		if !ok {
			panic("missing case model: " + tc.Model)
		}
		// Compile the original above, then use a fixed billing clock to verify
		// both sides of scheduled price changes independently of today's date.
		if tc.Now != "" {
			clock, err := time.Parse(time.RFC3339Nano, tc.Now)
			if err != nil {
				panic(fmt.Errorf("%s: invalid test clock: %w", tc.Name, err))
			}
			utc := clock.UTC()
			expression = strings.NewReplacer(
				"now()", fmt.Sprintf("date(%q)", tc.Now),
				`hour("UTC")`, strconv.Itoa(utc.Hour()),
				`weekday("UTC")`, strconv.Itoa(int(utc.Weekday())),
			).Replace(expression)
		}
		cost, _, err := billingexpr.RunExprWithRequest(expression, tc.Tokens, billingexpr.RequestInput{
			Body: tc.Body, Usage: tc.Usage, ImageCount: tc.ImageCount,
		})
		if err != nil {
			panic(fmt.Errorf("%s: %w", tc.Name, err))
		}
		usd := cost / 1_000_000
		if math.IsNaN(usd) || math.IsInf(usd, 0) || math.Abs(usd-tc.ExpectedUSD) > 1e-10 {
			panic(fmt.Errorf("%s: got USD %.12g, want %.12g", tc.Name, usd, tc.ExpectedUSD))
		}
	}
	fmt.Printf("Validated %d expressions and %d monetary cases against the New API engine\n", len(models), len(cases))
}
