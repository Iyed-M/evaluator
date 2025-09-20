package tokenizer

import "testing"

func bytesEq(b1, b2 []byte) bool {
	return string(b1) == string(b2)
}

func tokenEq(t1, t2 token) bool {
	return t1.Type == t2.Type && bytesEq(t1.Value, t2.Value)
}

func tokensEq(t1, t2 []token) bool {
	if len(t1) != len(t2) {
		return false
	}
	for i := range len(t1) {
		if !tokenEq(t1[i], t2[i]) {
			return false
		}
	}

	return true
}

func TestTokenizer_Tokenize(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		payload []byte
		want    []token
		wantErr bool
	}{
		{
			name:    "basic",
			payload: []byte("1 + 2"),
			want: []token{
				{Type: TokenValue, Value: []byte("1")},
				{Type: TokenOpPlus},
				{Type: TokenValue, Value: []byte("2")},
			},
		},
		{
			name:    "should pass",
			payload: []byte("   1  +  \t2-\t4.234 * 4.345353 "), want: []token{
				{Type: TokenValue, Value: []byte("1")},
				{Type: TokenOpPlus},
				{Type: TokenValue, Value: []byte("2")},
				{Type: TokenOpMinus},
				{Type: TokenValue, Value: []byte("4.234")},
			},
		},
		{
			name: "invalid symbols", wantErr: true,
			payload: []byte("1 + 23423 - aaa"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tok := NewTokenizer(tt.payload)
			got, gotErr := tok.Tokenize()
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Process() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Process() succeeded unexpectedly")
			}
			if !tokensEq(tt.want, got) {
				t.Errorf("Process() = %v, want %v", got, tt.want)
			}
		})
	}
}
