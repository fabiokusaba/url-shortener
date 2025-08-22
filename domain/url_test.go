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
