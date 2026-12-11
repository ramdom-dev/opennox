package opennox

import (
	"strings"
	"testing"
)

func TestParseSpawnArgs(t *testing.T) {
	tests := []struct {
		name       string
		tokens     []string
		want       spawnArgs
		wantErrSub string // empty means no error
	}{
		{
			name:   "item only",
			tokens: []string{"GreatSword"},
			want:   spawnArgs{Type: "GreatSword", Count: 1},
		},
		{
			name:   "legacy count",
			tokens: []string{"GreatSword", "3"},
			want:   spawnArgs{Type: "GreatSword", Count: 3},
		},
		{
			name:   "key count",
			tokens: []string{"GreatSword", "count=3"},
			want:   spawnArgs{Type: "GreatSword", Count: 3},
		},
		{
			name:   "zero count",
			tokens: []string{"GreatSword", "0"},
			want:   spawnArgs{Type: "GreatSword", Count: 0},
		},
		{
			name:   "key zero count",
			tokens: []string{"GreatSword", "count=0"},
			want:   spawnArgs{Type: "GreatSword", Count: 0},
		},
		{
			name:   "plus count",
			tokens: []string{"GreatSword", "+3"},
			want:   spawnArgs{Type: "GreatSword", Count: 3},
		},
		{
			name:   "zero padded count",
			tokens: []string{"GreatSword", "03"},
			want:   spawnArgs{Type: "GreatSword", Count: 3},
		},
		{
			name:   "material",
			tokens: []string{"GreatSword", "material=Material7"},
			want:   spawnArgs{Type: "GreatSword", Count: 1, Mods: [4]string{"Material7", "", "", ""}},
		},
		{
			name:   "quality",
			tokens: []string{"GreatSword", "quality=ArmorQuality1"},
			want:   spawnArgs{Type: "GreatSword", Count: 1, Mods: [4]string{"", "ArmorQuality1", "", ""}},
		},
		{
			name:   "effectiveness alias",
			tokens: []string{"GreatSword", "effectiveness=ArmorQuality1"},
			want:   spawnArgs{Type: "GreatSword", Count: 1, Mods: [4]string{"", "ArmorQuality1", "", ""}},
		},
		{
			name:   "enchantments",
			tokens: []string{"GreatSword", "enchant1=Replenishment1", "enchant2=Lightning3"},
			want:   spawnArgs{Type: "GreatSword", Count: 1, Mods: [4]string{"", "", "Replenishment1", "Lightning3"}},
		},
		{
			name:   "count and options in any order",
			tokens: []string{"GreatSword", "2", "enchant1=Replenishment1", "material=Material7"},
			want:   spawnArgs{Type: "GreatSword", Count: 2, Mods: [4]string{"Material7", "", "Replenishment1", ""}},
		},
		{
			name:   "key count after options",
			tokens: []string{"GreatSword", "material=Material7", "count=2"},
			want:   spawnArgs{Type: "GreatSword", Count: 2, Mods: [4]string{"Material7", "", "", ""}},
		},
		{
			name:   "all slots",
			tokens: []string{"GreatSword", "material=Material7", "quality=ArmorQuality1", "enchant1=Replenishment1", "enchant2=Lightning3"},
			want:   spawnArgs{Type: "GreatSword", Count: 1, Mods: [4]string{"Material7", "ArmorQuality1", "Replenishment1", "Lightning3"}},
		},
		{
			name:   "keys are case insensitive",
			tokens: []string{"GreatSword", "MATERIAL=Material7", "QUALITY=ArmorQuality1"},
			want:   spawnArgs{Type: "GreatSword", Count: 1, Mods: [4]string{"Material7", "ArmorQuality1", "", ""}},
		},
		{
			name:       "missing object name",
			tokens:     nil,
			wantErrSub: "expected an object name",
		},
		{
			name:       "invalid bare token",
			tokens:     []string{"GreatSword", "abc"},
			wantErrSub: "expected a count or key=value",
		},
		{
			name:       "two bare counts",
			tokens:     []string{"GreatSword", "1", "2"},
			wantErrSub: "unexpected argument",
		},
		{
			name:       "bare count and key count",
			tokens:     []string{"GreatSword", "count=1", "2"},
			wantErrSub: "unexpected argument",
		},
		{
			name:       "key count and bare count",
			tokens:     []string{"GreatSword", "1", "count=2"},
			wantErrSub: "count specified more than once",
		},
		{
			name:       "duplicate key count",
			tokens:     []string{"GreatSword", "count=1", "count=2"},
			wantErrSub: "count specified more than once",
		},
		{
			name:       "unknown option",
			tokens:     []string{"GreatSword", "bogus=x"},
			wantErrSub: "unknown option",
		},
		{
			name:       "empty material",
			tokens:     []string{"GreatSword", "material="},
			wantErrSub: "empty value",
		},
		{
			name:       "duplicate material",
			tokens:     []string{"GreatSword", "material=Material1", "material=Material7"},
			wantErrSub: "material specified more than once",
		},
		{
			name:       "duplicate quality",
			tokens:     []string{"GreatSword", "quality=ArmorQuality1", "quality=ArmorQuality2"},
			wantErrSub: "quality specified more than once",
		},
		{
			name:       "quality and effectiveness conflict",
			tokens:     []string{"GreatSword", "quality=ArmorQuality1", "effectiveness=ArmorQuality2"},
			wantErrSub: "quality specified more than once",
		},
		{
			name:       "duplicate enchant1",
			tokens:     []string{"GreatSword", "enchant1=Replenishment1", "enchant1=Replenishment2"},
			wantErrSub: "enchant1 specified more than once",
		},
		{
			name:       "duplicate enchant2",
			tokens:     []string{"GreatSword", "enchant2=Lightning1", "enchant2=Lightning2"},
			wantErrSub: "enchant2 specified more than once",
		},
		{
			name:       "invalid key count",
			tokens:     []string{"GreatSword", "count=abc"},
			wantErrSub: "count must be an integer",
		},
		{
			name:       "negative count",
			tokens:     []string{"GreatSword", "-1"},
			wantErrSub: "count must not be negative",
		},
		{
			name:       "negative key count",
			tokens:     []string{"GreatSword", "count=-1"},
			wantErrSub: "count must not be negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseSpawnArgs(tt.tokens)
			if tt.wantErrSub != "" {
				if err == nil {
					t.Fatalf("parseSpawnArgs(%q) = %+v, want error containing %q", tt.tokens, got, tt.wantErrSub)
				}
				if !strings.Contains(err.Error(), tt.wantErrSub) {
					t.Fatalf("parseSpawnArgs(%q) error = %q, want substring %q", tt.tokens, err, tt.wantErrSub)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseSpawnArgs(%q) error = %v", tt.tokens, err)
			}
			if got != tt.want {
				t.Errorf("parseSpawnArgs(%q) = %+v, want %+v", tt.tokens, got, tt.want)
			}
		})
	}
}
