package docurl

import "testing"

func TestParse(t *testing.T) {
	tests := []struct {
		input   string
		want    string
		wantErr bool
	}{
		{
			input: "https://docs.google.com/document/d/1AbC_dEf-GhI/edit",
			want:  "1AbC_dEf-GhI",
		},
		{
			input: "https://docs.google.com/document/d/1AbC_dEf-GhI/edit#heading=h.xyz",
			want:  "1AbC_dEf-GhI",
		},
		{
			input: "docs.google.com/document/d/1AbC_dEf-GhI",
			want:  "1AbC_dEf-GhI",
		},
		{
			input: "1AbC_dEf-GhI",
			want:  "1AbC_dEf-GhI",
		},
		{
			input:   "",
			wantErr: true,
		},
		{
			input:   "https://docs.google.com/spreadsheets/d/123/edit",
			wantErr: true,
		},
		{
			input:   "not a url at all!",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := Parse(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Parse(%q) = %q, want error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("Parse(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
