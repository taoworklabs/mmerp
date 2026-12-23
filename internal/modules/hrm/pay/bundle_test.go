package pay_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// Every fault an author can make is refused with the object it is in.
func TestParseRefuses(t *testing.T) {
	good := string(file(t, "xland.json"))
	for _, c := range []struct{ name, old, new, want string }{
		{"unknown field", `"country": "xx",`, `"country": "xx", "formula": "a*b",`, "formula"},
		{"unknown field of an element", `"class": "contribution",`, `"class": "contribution", "window": "year",`, "window"},
		{"number, not text", `"value": "0.06"`, `"value": 0.06`, "value"},
		{"exponent", `"value": "0.06"`, `"value": "6e-2"`, "plain number"},
		{"negative", `"value": "0.06"`, `"value": "-0.06"`, "plain number"},
		{"rate above 1", `"value": "0.06"`, `"value": "6"`, "above 1"},
		{"another format", `"format": 1`, `"format": 2`, "format 2"},
		{"foreign ID", `"id": "xx.training",`, `"id": "yy.training",`, "yy.training"},
		{"foreign jurisdiction", `"jurisdiction": "xx.north"`, `"jurisdiction": "yy.north"`, "outside xx"},
		{"not a date", `"from": "2026-10-01"`, `"from": "2026-10-32"`, "not a date"},
		{"same version twice", `"from": "2026-10-01"`, `"from": "2026-01-01"`, "two versions"},
		{"steps that fall", `"upper": "250000"`, `"upper": "80000"`, "do not rise"},
		{"schedule with a bound at the end", `{"rate": "0.3"}`, `{"upper": "900000", "rate": "0.3"}`, "upper bound"},
		{"unknown recognition", `"class": "tax",`, `"class": "tax", "recognition": "accrued",`, "accrued"},
		{"unknown use", `"value": "0.06"`, `"value": "0.06", "use": "weekly"`, "weekly"},
		{"payroll rule on a value for settling a year", `"value": "0.005"`, `"value": "0.005", "use": "annual"`, "only for settling a year"},
		{"unknown method", `"method": "brackets"`, `"method": "formula"`, `"formula"`},
		{"unknown argument", `{"employer": "$xx.training_rate"}`, `{"employer": "$xx.training_rate", "unit": "1"}`, "unit"},
		{"no rate at all", `{"employer": "$xx.training_rate"}`, `{}`, "neither side"},
		{"unknown fact", `"fact": "age"`, `"fact": "shoe_size"`, "shoe_size"},
		{"unknown operator", `"op": ">="`, `"op": "~"`, `"~"`},
		{"unknown param", `"$xx.unemployment_cap"`, `"$xx.unemployment_top"`, "xx.unemployment_top"},
		{"param that starts too late", `"id": "xx.training_rate", "kind": "rate", "from": "2026-01-01"`, `"id": "xx.training_rate", "kind": "rate", "from": "2026-05-01"`, "param_missing: xx.training_rate"},
		{"one ID for a param and an element", `xx.training_rate`, `xx.training`, "both a param and an element"},
		{"undeclared tag", `["xx.insurable", "xx.taxable"]`, `["xx.taxable"]`, "xx.insurable"},
		{"floor above the cap", `"value": "1000000"`, `"value": "99999"`, "above cap"},
		{"schedule used as a rate", `{"employer": "$xx.training_rate"}`, `{"employer": "$xx.tax_table"}`, "plain number"},
		{"capability left out", `"leave": {"support": "unsupported"},`, ``, "leave is not declared"},
		{"partial without saying what", `"taxation": {"support": "supported"}`, `"taxation": {"support": "partial"}`, "missing"},
		{"claims code it does not have", `"statutory_reporting": {"support": "unsupported"}`, `"statutory_reporting": {"support": "supported"}`, "needs code"},
		{"denies a tax it has", `"taxation": {"support": "supported"}`, `"taxation": {"support": "unsupported"}`, "does not match"},
	} {
		if !strings.Contains(good, c.old) {
			t.Errorf("%s: the fixture has no %s", c.name, c.old)
			continue
		}
		if _, err := pay.Parse([]byte(strings.ReplaceAll(good, c.old, c.new)), pay.Extension{}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want one about %q", c.name, err, c.want)
		}
	}
	if _, err := pay.Parse([]byte(good+"{}"), pay.Extension{}); err == nil {
		t.Error("two bundles in one file were accepted")
	}
}

func TestProgressive(t *testing.T) {
	ten, thirty := dec("10"), dec("30")
	steps := []pay.Bracket{{Upper: &ten, Rate: dec("0.1")}, {Upper: &thirty, Rate: dec("0.2")}, {Rate: dec("0.5")}}
	for base, want := range map[string]string{"-5": "0", "0": "0", "1": "0.1", "9": "0.9", "10": "1", "11": "1.2", "30": "5", "31": "5.5", "100": "40"} {
		if got := pay.Progressive(steps, dec(base)); !got.Equal(dec(want)) {
			t.Errorf("%s: got %s, want %s", base, got, want)
		}
	}
}

// Half a unit rounds away from zero on its own; over a total, only the sum rounds.
func TestColumn(t *testing.T) {
	raw := []decimal.Decimal{dec("0.5"), dec("1.5"), dec("-0.5"), dec("2.49")}
	if got := pay.Column(platform.RoundLine, raw); !slices.Equal(got, []int64{1, 2, -1, 2}) {
		t.Errorf("line: %v", got)
	}
	total := pay.Column(platform.RoundTotal, raw) // 3.99
	if sum := total[0] + total[1] + total[2] + total[3]; sum != 4 {
		t.Errorf("total: %v adds up to %d", total, sum)
	}
	if got := pay.Column(platform.RoundTotal, nil); len(got) != 0 {
		t.Errorf("no one: %v", got)
	}
}

// The core names no country, fund or currency: those are in the bundles.
func TestNamesNoCountry(t *testing.T) {
	country := regexp.MustCompile(`(?i)\b(vn|sg|xx|us|jp|viet ?nam(ese)?|singapore|xland|bhxh|bhyt|bhtn|cpf|pit|vnd|sgd|usd)\b|đ|social insurance|trade union`)
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	read := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		read++
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if m := country.FindString(line); m != "" {
				t.Errorf("%s:%d names %q", f, i+1, m)
			}
		}
	}
	if read == 0 {
		t.Error("no file read")
	}
}
