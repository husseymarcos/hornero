package pricing_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"app/internal/pricing"
)

var (
	testQuotes = pricing.Quotes{Oficial: 165500, MEP: 166310, Cripto: 174730}
	testRates  = pricing.Rates{IVA: 2100, IIBB: 200, Ganancias: 3000}
)

func baseInput() pricing.Input {
	return pricing.Input{
		Share:         pricing.Share{Numerator: 1, Denominator: 1},
		Quotes:        testQuotes,
		Rates:         testRates,
		PaymentMethod: pricing.LocalARS,
		TaxType:       pricing.TaxExterior,
	}
}

func TestExactCases(t *testing.T) {
	tests := []struct {
		name  string
		input func() pricing.Input
		want  pricing.Result
	}{
		{
			name: "USD 10 local_ars",
			input: func() pricing.Input {
				in := baseInput()
				in.Amount = 1000
				in.Currency = pricing.USD
				return in
			},
			want: pricing.Result{
				BaseARS:    1655000,
				IVA:        347550,
				IIBB:       33100,
				Ganancias:  496500,
				TotalARS:   2532150,
				UsedQuotes: pricing.Quotes{Oficial: 165500},
			},
		},
		{
			name: "USD 10 local_usd",
			input: func() pricing.Input {
				in := baseInput()
				in.Amount = 1000
				in.Currency = pricing.USD
				in.PaymentMethod = pricing.LocalUSD
				return in
			},
			want: pricing.Result{
				BaseARS:    1663100,
				IVA:        347550,
				IIBB:       33100,
				TotalARS:   2043750,
				USDPaid:    1000,
				UsedQuotes: pricing.Quotes{Oficial: 165500, MEP: 166310},
			},
		},
		{
			name: "USD 10 global sin IVA",
			input: func() pricing.Input {
				in := baseInput()
				in.Amount = 1000
				in.Currency = pricing.USD
				in.PaymentMethod = pricing.Global
				return in
			},
			want: pricing.Result{
				BaseARS:    1747300,
				TotalARS:   1747300,
				UsedQuotes: pricing.Quotes{Cripto: 174730},
			},
		},
		{
			name: "USD 10 global con IVA",
			input: func() pricing.Input {
				in := baseInput()
				in.Amount = 1000
				in.Currency = pricing.USD
				in.PaymentMethod = pricing.Global
				in.GlobalChargesIVA = true
				return in
			},
			want: pricing.Result{
				BaseARS:    1747300,
				IVA:        366933,
				TotalARS:   2114233,
				UsedQuotes: pricing.Quotes{Cripto: 174730},
			},
		},
		{
			name: "USD 2,99 local_ars",
			input: func() pricing.Input {
				in := baseInput()
				in.Amount = 299
				in.Currency = pricing.USD
				return in
			},
			want: pricing.Result{
				BaseARS:    494845,
				IVA:        103917,
				IIBB:       9897,
				Ganancias:  148454,
				TotalARS:   757113,
				UsedQuotes: pricing.Quotes{Oficial: 165500},
			},
		},
		{
			name: "USD 10 dividido 3 local_ars",
			input: func() pricing.Input {
				in := baseInput()
				in.Amount = 1000
				in.Currency = pricing.USD
				in.Share = pricing.Share{Numerator: 1, Denominator: 3}
				return in
			},
			want: pricing.Result{
				BaseARS:    551115,
				IVA:        115734,
				IIBB:       11022,
				Ganancias:  165335,
				TotalARS:   843206,
				UsedQuotes: pricing.Quotes{Oficial: 165500},
			},
		},
		{
			name: "ARS 10.000 exterior",
			input: func() pricing.Input {
				in := baseInput()
				in.Amount = 1000000
				in.Currency = pricing.ARS
				return in
			},
			want: pricing.Result{
				BaseARS:  1000000,
				IVA:      210000,
				IIBB:     20000,
				TotalARS: 1230000,
			},
		},
		{
			name: "ARS 600.000 local",
			input: func() pricing.Input {
				in := baseInput()
				in.Amount = 60000000
				in.Currency = pricing.ARS
				in.TaxType = pricing.TaxLocal
				return in
			},
			want: pricing.Result{
				BaseARS:  60000000,
				TotalARS: 60000000,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := pricing.Calculate(tt.input())
			if err != nil {
				t.Fatalf("Calculate() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Calculate() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLocalUSDShowsBothParts(t *testing.T) {
	in := baseInput()
	in.Amount = 1000
	in.Currency = pricing.USD
	in.PaymentMethod = pricing.LocalUSD

	got, err := pricing.Calculate(in)
	if err != nil {
		t.Fatalf("Calculate() error = %v", err)
	}
	if got.USDPaid != 1000 {
		t.Errorf("USDPaid = %d, want 1000", got.USDPaid)
	}
	if got.Taxes() != 380650 {
		t.Errorf("Taxes() = %d, want 380650", got.Taxes())
	}
	if got.TotalARS != 2043750 {
		t.Errorf("TotalARS = %d, want 2043750", got.TotalARS)
	}
}

func TestUnknownMatchesLocalARSAndIsEstimated(t *testing.T) {
	tests := []struct {
		name  string
		build func(pricing.PaymentMethod) pricing.Input
	}{
		{
			name: "USD",
			build: func(method pricing.PaymentMethod) pricing.Input {
				in := baseInput()
				in.Amount = 1000
				in.Currency = pricing.USD
				in.PaymentMethod = method
				return in
			},
		},
		{
			name: "ARS",
			build: func(method pricing.PaymentMethod) pricing.Input {
				in := baseInput()
				in.Amount = 1000000
				in.Currency = pricing.ARS
				in.PaymentMethod = method
				return in
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			local, err := pricing.Calculate(tt.build(pricing.LocalARS))
			if err != nil {
				t.Fatalf("Calculate(local_ars) error = %v", err)
			}
			unknown, err := pricing.Calculate(tt.build(pricing.Unknown))
			if err != nil {
				t.Fatalf("Calculate(unknown) error = %v", err)
			}

			if unknown.Estimated != true {
				t.Errorf("unknown.Estimated = %v, want true", unknown.Estimated)
			}
			if local.Estimated != false {
				t.Errorf("local.Estimated = %v, want false", local.Estimated)
			}

			want := local
			want.Estimated = true
			if unknown != want {
				t.Errorf("Calculate(unknown) = %+v, want %+v", unknown, want)
			}
		})
	}
}

func TestCustomUsesOwnRatesAndSameQuoteRules(t *testing.T) {
	t.Run("ARS applies all three rates", func(t *testing.T) {
		in := baseInput()
		in.Amount = 1000
		in.Currency = pricing.ARS
		in.TaxType = pricing.TaxCustom
		in.Rates = pricing.Rates{IVA: 1000, IIBB: 500, Ganancias: 700}

		got, err := pricing.Calculate(in)
		if err != nil {
			t.Fatalf("Calculate() error = %v", err)
		}
		want := pricing.Result{
			BaseARS:   1000,
			IVA:       100,
			IIBB:      50,
			Ganancias: 70,
			TotalARS:  1220,
		}
		if got != want {
			t.Errorf("Calculate() = %+v, want %+v", got, want)
		}
	})

	t.Run("USD local_usd keeps MEP base and official tax base", func(t *testing.T) {
		in := baseInput()
		in.Amount = 1000
		in.Currency = pricing.USD
		in.PaymentMethod = pricing.LocalUSD
		in.TaxType = pricing.TaxCustom
		in.Rates = pricing.Rates{IVA: 1000, IIBB: 500, Ganancias: 700}

		got, err := pricing.Calculate(in)
		if err != nil {
			t.Fatalf("Calculate() error = %v", err)
		}
		want := pricing.Result{
			BaseARS:    1663100,
			IVA:        165500,
			IIBB:       82750,
			Ganancias:  115850,
			TotalARS:   2027200,
			USDPaid:    1000,
			UsedQuotes: pricing.Quotes{Oficial: 165500, MEP: 166310},
		}
		if got != want {
			t.Errorf("Calculate() = %+v, want %+v", got, want)
		}
	})
}

func TestGeneratedInputsTotalIsSumOfBreakdown(t *testing.T) {
	rng := rand.New(rand.NewPCG(20261226, 4))
	currencies := []pricing.Currency{pricing.ARS, pricing.USD}
	methods := []pricing.PaymentMethod{pricing.LocalARS, pricing.LocalUSD, pricing.Global, pricing.Unknown}
	taxTypes := []pricing.TaxType{pricing.TaxLocal, pricing.TaxExterior, pricing.TaxCustom}

	for i := 0; i < 1000; i++ {
		den := rng.Int64N(12) + 1
		num := rng.Int64N(den) + 1

		in := pricing.Input{
			Amount:        rng.Int64N(1_000_000_000),
			Currency:      currencies[rng.IntN(len(currencies))],
			Share:         pricing.Share{Numerator: num, Denominator: den},
			TaxType:       taxTypes[rng.IntN(len(taxTypes))],
			PaymentMethod: methods[rng.IntN(len(methods))],
			Quotes: pricing.Quotes{
				Oficial: rng.Int64N(2_000_000) + 1,
				MEP:     rng.Int64N(2_000_000) + 1,
				Cripto:  rng.Int64N(2_000_000) + 1,
			},
			Rates: pricing.Rates{
				IVA:       rng.Int64N(10001),
				IIBB:      rng.Int64N(10001),
				Ganancias: rng.Int64N(10001),
			},
			GlobalChargesIVA: rng.IntN(2) == 1,
		}

		got, err := pricing.Calculate(in)
		if err != nil {
			t.Fatalf("case %d: Calculate(%+v) error = %v", i, in, err)
		}
		if got.BaseARS < 0 || got.IVA < 0 || got.IIBB < 0 || got.Ganancias < 0 || got.TotalARS < 0 {
			t.Fatalf("case %d: negative component: %+v", i, got)
		}
		wantTotal := got.BaseARS + got.IVA + got.IIBB + got.Ganancias
		if got.TotalARS != wantTotal {
			t.Fatalf("case %d: TotalARS = %d, want sum of breakdown %d (%+v)", i, got.TotalARS, wantTotal, got)
		}
		if got.Taxes() != got.IVA+got.IIBB+got.Ganancias {
			t.Fatalf("case %d: Taxes() = %d, want %d", i, got.Taxes(), got.IVA+got.IIBB+got.Ganancias)
		}
		if got.Estimated != (in.PaymentMethod == pricing.Unknown) {
			t.Fatalf("case %d: Estimated = %v, method = %s", i, got.Estimated, in.PaymentMethod)
		}
	}
}

func TestMissingQuotes(t *testing.T) {
	tests := []struct {
		name      string
		build     func() pricing.Input
		wantQuote pricing.QuoteName
	}{
		{
			name: "local_ars needs oficial",
			build: func() pricing.Input {
				in := baseInput()
				in.Amount = 1000
				in.Currency = pricing.USD
				in.Quotes = pricing.Quotes{MEP: 166310, Cripto: 174730}
				return in
			},
			wantQuote: pricing.QuoteOficial,
		},
		{
			name: "local_usd needs mep",
			build: func() pricing.Input {
				in := baseInput()
				in.Amount = 1000
				in.Currency = pricing.USD
				in.PaymentMethod = pricing.LocalUSD
				in.Quotes = pricing.Quotes{Oficial: 165500, Cripto: 174730}
				return in
			},
			wantQuote: pricing.QuoteMEP,
		},
		{
			name: "local_usd needs oficial for taxes",
			build: func() pricing.Input {
				in := baseInput()
				in.Amount = 1000
				in.Currency = pricing.USD
				in.PaymentMethod = pricing.LocalUSD
				in.Quotes = pricing.Quotes{MEP: 166310, Cripto: 174730}
				return in
			},
			wantQuote: pricing.QuoteOficial,
		},
		{
			name: "global needs cripto",
			build: func() pricing.Input {
				in := baseInput()
				in.Amount = 1000
				in.Currency = pricing.USD
				in.PaymentMethod = pricing.Global
				in.Quotes = pricing.Quotes{Oficial: 165500, MEP: 166310}
				return in
			},
			wantQuote: pricing.QuoteCripto,
		},
		{
			name: "local USD needs oficial",
			build: func() pricing.Input {
				in := baseInput()
				in.Amount = 1000
				in.Currency = pricing.USD
				in.TaxType = pricing.TaxLocal
				in.Quotes = pricing.Quotes{MEP: 166310, Cripto: 174730}
				return in
			},
			wantQuote: pricing.QuoteOficial,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := pricing.Calculate(tt.build())
			if err == nil {
				t.Fatal("Calculate() error = nil, want missing quote error")
			}
			if !errors.Is(err, pricing.ErrMissingQuote) {
				t.Errorf("errors.Is(err, ErrMissingQuote) = false; err = %v", err)
			}
			var missing *pricing.MissingQuoteError
			if !errors.As(err, &missing) {
				t.Fatalf("errors.As(err, *MissingQuoteError) = false; err = %v", err)
			}
			if missing.Quote != tt.wantQuote {
				t.Errorf("missing quote = %q, want %q", missing.Quote, tt.wantQuote)
			}
		})
	}
}

func TestUnusedQuotesMayBeAbsent(t *testing.T) {
	tests := []struct {
		name  string
		input pricing.Input
	}{
		{
			name: "local_ars only needs oficial",
			input: pricing.Input{
				Amount: 1000, Currency: pricing.USD, Share: whole(), TaxType: pricing.TaxExterior,
				PaymentMethod: pricing.LocalARS, Quotes: pricing.Quotes{Oficial: 165500}, Rates: testRates,
			},
		},
		{
			name: "global only needs cripto",
			input: pricing.Input{
				Amount: 1000, Currency: pricing.USD, Share: whole(), TaxType: pricing.TaxExterior,
				PaymentMethod: pricing.Global, Quotes: pricing.Quotes{Cripto: 174730}, Rates: testRates,
			},
		},
		{
			name: "ARS needs no quotes",
			input: pricing.Input{
				Amount: 1000000, Currency: pricing.ARS, Share: whole(), TaxType: pricing.TaxExterior,
				PaymentMethod: pricing.LocalARS, Rates: testRates,
			},
		},
		{
			name: "local USD only needs oficial",
			input: pricing.Input{
				Amount: 1000, Currency: pricing.USD, Share: whole(), TaxType: pricing.TaxLocal,
				PaymentMethod: pricing.LocalARS, Quotes: pricing.Quotes{Oficial: 165500}, Rates: testRates,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := pricing.Calculate(tt.input); err != nil {
				t.Fatalf("Calculate() error = %v", err)
			}
		})
	}
}

func TestInputErrors(t *testing.T) {
	t.Run("negative amount", func(t *testing.T) {
		in := baseInput()
		in.Amount = -1
		in.Currency = pricing.ARS
		if _, err := pricing.Calculate(in); !errors.Is(err, pricing.ErrNegativeAmount) {
			t.Errorf("error = %v, want ErrNegativeAmount", err)
		}
	})

	t.Run("invalid share", func(t *testing.T) {
		shares := []pricing.Share{
			{Numerator: 0, Denominator: 1},
			{Numerator: 1, Denominator: 0},
			{Numerator: -1, Denominator: 2},
			{Numerator: 1, Denominator: -2},
			{Numerator: 3, Denominator: 2},
		}
		for _, share := range shares {
			in := baseInput()
			in.Amount = 1000
			in.Currency = pricing.ARS
			in.Share = share
			if _, err := pricing.Calculate(in); !errors.Is(err, pricing.ErrInvalidShare) {
				t.Errorf("share %+v: error = %v, want ErrInvalidShare", share, err)
			}
		}
	})

	t.Run("invalid enum values and rates", func(t *testing.T) {
		cases := []struct {
			name string
			edit func(*pricing.Input)
			want error
		}{
			{"currency", func(in *pricing.Input) { in.Currency = "EUR" }, pricing.ErrInvalidCurrency},
			{"tax type", func(in *pricing.Input) { in.TaxType = "otro" }, pricing.ErrInvalidTaxType},
			{"payment method", func(in *pricing.Input) { in.PaymentMethod = "otro" }, pricing.ErrInvalidPaymentMethod},
			{"negative IVA", func(in *pricing.Input) { in.Rates.IVA = -1 }, pricing.ErrInvalidTaxRate},
			{"IIBB over 100%", func(in *pricing.Input) { in.Rates.IIBB = 10001 }, pricing.ErrInvalidTaxRate},
			{"Ganancias over 100%", func(in *pricing.Input) { in.Rates.Ganancias = 10001 }, pricing.ErrInvalidTaxRate},
		}
		for _, tc := range cases {
			in := baseInput()
			in.Amount = 1000
			in.Currency = pricing.ARS
			tc.edit(&in)
			if _, err := pricing.Calculate(in); !errors.Is(err, tc.want) {
				t.Errorf("%s: error = %v, want %v", tc.name, err, tc.want)
			}
		}
	})
}

func TestRoundingHalfUp(t *testing.T) {
	t.Run("share rounds half up before conversion", func(t *testing.T) {
		in := baseInput()
		in.Amount = 5
		in.Currency = pricing.ARS
		in.TaxType = pricing.TaxLocal
		in.Share = pricing.Share{Numerator: 1, Denominator: 2}
		got, err := pricing.Calculate(in)
		if err != nil {
			t.Fatalf("Calculate() error = %v", err)
		}
		if got.BaseARS != 3 {
			t.Errorf("BaseARS = %d, want 3", got.BaseARS)
		}
	})

	t.Run("tax rounds exact half up", func(t *testing.T) {
		in := baseInput()
		in.Amount = 1000 // ARS 10,00
		in.Currency = pricing.ARS
		in.TaxType = pricing.TaxCustom
		in.Rates = pricing.Rates{IVA: 50, IIBB: 0, Ganancias: 0} // 0,5%
		got, err := pricing.Calculate(in)
		if err != nil {
			t.Fatalf("Calculate() error = %v", err)
		}
		if got.IVA != 5 {
			t.Errorf("IVA = %d, want 5 (1000 * 50 / 10000 = 5)", got.IVA)
		}

		in.Amount = 100 // 100 * 50 / 10000 = 0.5 -> 1
		got, err = pricing.Calculate(in)
		if err != nil {
			t.Fatalf("Calculate() error = %v", err)
		}
		if got.IVA != 1 {
			t.Errorf("IVA = %d, want 1", got.IVA)
		}
	})
}

func TestPackageIsPureAndHasNoFloat(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	files := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		files++

		src, err := os.ReadFile(filepath.Join(".", name))
		if err != nil {
			t.Fatalf("ReadFile(%s): %v", name, err)
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, src, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("ParseFile(%s): %v", name, err)
		}
		for _, spec := range file.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatalf("Unquote import in %s: %v", name, err)
			}
			forbidden := path == "time" || strings.HasPrefix(path, "net") ||
				strings.HasPrefix(path, "database") || strings.Contains(path, "http") ||
				strings.HasPrefix(path, "go.laravel.com")
			if forbidden {
				t.Errorf("%s imports forbidden package %q", name, path)
			}
		}

		file, err = parser.ParseFile(token.NewFileSet(), name, src, 0)
		if err != nil {
			t.Fatalf("ParseFile(%s): %v", name, err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.BasicLit:
				if n.Kind == token.FLOAT {
					t.Errorf("%s has float literal %s", name, n.Value)
				}
			case *ast.Ident:
				if n.Name == "float32" || n.Name == "float64" {
					t.Errorf("%s uses %s", name, n.Name)
				}
			}
			return true
		})
	}

	if files == 0 {
		t.Fatal("no production Go files found")
	}
}

func whole() pricing.Share {
	return pricing.Share{Numerator: 1, Denominator: 1}
}
