package domain

import "testing"

func TestShouldParseAndValidateUrlFormat(t *testing.T) {
	tests := map[string]struct {
		url     string
		success bool
	}{
		"valid-url-https": {
			"https://fabiokusaba.com.br",
			true,
		},
		"valid-url-http": {
			"http://fabiokusaba.com.br",
			true,
		},
		"invalid-url-scheme": {
			"fabiokusaba.com.br",
			false,
		},
		"invalid-url-host": {
			"http://",
			false,
		},
	}

	for n, v := range tests {
		t.Run(n, func(t *testing.T) {
			_, err := NewURL(v.url)
			if err != nil && v.success {
				t.Errorf("Unexpected error when parsing url %v", err)
			}
		})
	}
}

func TestShouldConvertFromDecimalToBase62(t *testing.T) {
	base62 := convertToBase62(25670)
	if base62 != "6g2" {
		t.Errorf("Expected base62 %s different from actual %s", "6g2", base62)
	}

	base62 = convertToBase62(4567894)
	if base62 != "JAJi" {
		t.Errorf("Expected base62 %s different from actual %s", "JAJi", base62)
	}
}

func TestShouldConvertFromBase62ToDecimal(t *testing.T) {
	decimal, _ := convertToDecimal("6g2")
	if decimal != 25670 {
		t.Errorf("Expected decimal %d different from actual %d", 25670, decimal)
	}
}
