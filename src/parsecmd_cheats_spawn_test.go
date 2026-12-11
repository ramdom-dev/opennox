package opennox

import (
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/brutusmcforce/opennox/libs/object"
	"github.com/brutusmcforce/opennox/server"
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
			want:   spawnArgs{Type: "GreatSword", Count: 1, Mods: [4]string{"", "Material7", "", ""}},
		},
		{
			name:   "quality",
			tokens: []string{"GreatSword", "quality=ArmorQuality1"},
			want:   spawnArgs{Type: "GreatSword", Count: 1, Mods: [4]string{"ArmorQuality1", "", "", ""}},
		},
		{
			name:   "effectiveness alias",
			tokens: []string{"GreatSword", "effectiveness=ArmorQuality1"},
			want:   spawnArgs{Type: "GreatSword", Count: 1, Mods: [4]string{"ArmorQuality1", "", "", ""}},
		},
		{
			name:   "enchantments",
			tokens: []string{"GreatSword", "enchant1=Replenishment1", "enchant2=Lightning3"},
			want:   spawnArgs{Type: "GreatSword", Count: 1, Mods: [4]string{"", "", "Replenishment1", "Lightning3"}},
		},
		{
			name:   "count and options in any order",
			tokens: []string{"GreatSword", "2", "enchant1=Replenishment1", "material=Material7"},
			want:   spawnArgs{Type: "GreatSword", Count: 2, Mods: [4]string{"", "Material7", "Replenishment1", ""}},
		},
		{
			name:   "key count after options",
			tokens: []string{"GreatSword", "material=Material7", "count=2"},
			want:   spawnArgs{Type: "GreatSword", Count: 2, Mods: [4]string{"", "Material7", "", ""}},
		},
		{
			name:   "all slots",
			tokens: []string{"GreatSword", "material=Material7", "quality=ArmorQuality1", "enchant1=Replenishment1", "enchant2=Lightning3"},
			want:   spawnArgs{Type: "GreatSword", Count: 1, Mods: [4]string{"ArmorQuality1", "Material7", "Replenishment1", "Lightning3"}},
		},
		{
			name:   "keys are case insensitive",
			tokens: []string{"GreatSword", "MATERIAL=Material7", "QUALITY=ArmorQuality1"},
			want:   spawnArgs{Type: "GreatSword", Count: 1, Mods: [4]string{"ArmorQuality1", "Material7", "", ""}},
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

// The parser must use the same slot order as server.ModifierInitData:
// effectiveness, material, primary enchantment, secondary enchantment.
func TestParseSpawnArgsEngineSlotOrder(t *testing.T) {
	args, err := parseSpawnArgs([]string{
		"GreatSword",
		"material=Material7",
		"quality=ArmorQuality1",
		"enchant1=Replenishment1",
		"enchant2=Lightning3",
	})
	if err != nil {
		t.Fatalf("parseSpawnArgs: %v", err)
	}
	want := [4]string{"ArmorQuality1", "Material7", "Replenishment1", "Lightning3"}
	if args.Mods != want {
		t.Fatalf("Mods = %v, want %v (effectiveness, material, enchant1, enchant2)", args.Mods, want)
	}
}

// spawnAttrsWithMods must replace only the requested slots and keep the item's
// other defaults, including Field16.
func TestSpawnAttrsWithMods(t *testing.T) {
	base := server.ModifierInitData{
		Modifiers: [4]*server.ModifierEff{
			{Ind4: 0},
			{Ind4: 1},
			{Ind4: 2},
			{Ind4: 3},
		},
		Field16: 42,
	}
	mods := [4]*server.ModifierEff{
		{Ind4: 10},
		nil,
		{Ind4: 12},
		nil,
	}
	got := spawnAttrsWithMods(base, mods)

	if got.Field16 != base.Field16 {
		t.Errorf("Field16 = %d, want %d", got.Field16, base.Field16)
	}
	if got.Modifiers[0] != mods[0] {
		t.Errorf("Modifiers[0] = %p, want the requested modifier %p", got.Modifiers[0], mods[0])
	}
	if got.Modifiers[1] != base.Modifiers[1] {
		t.Errorf("Modifiers[1] = %p, want the default modifier %p", got.Modifiers[1], base.Modifiers[1])
	}
	if got.Modifiers[2] != mods[2] {
		t.Errorf("Modifiers[2] = %p, want the requested modifier %p", got.Modifiers[2], mods[2])
	}
	if got.Modifiers[3] != base.Modifiers[3] {
		t.Errorf("Modifiers[3] = %p, want the default modifier %p", got.Modifiers[3], base.Modifiers[3])
	}
}

// The parser's slots and the engine's property slots must line up:
// 0 = quality/effectiveness, 1 = material, 2 = enchant1, 3 = enchant2.
func TestSpawnModsUseEngineSlots(t *testing.T) {
	args, err := parseSpawnArgs([]string{
		"GreatSword",
		"material=Material7",
		"quality=ArmorQuality1",
		"enchant1=Replenishment1",
		"enchant2=Lightning3",
	})
	if err != nil {
		t.Fatalf("parseSpawnArgs: %v", err)
	}

	// Stand-ins for the descriptors that resolveSpawnMods would return.
	byName := map[string]*server.ModifierEff{
		"ArmorQuality1":  {Ind4: 0},
		"Material7":      {Ind4: 1},
		"Replenishment1": {Ind4: 2},
		"Lightning3":     {Ind4: 3},
	}
	var mods [4]*server.ModifierEff
	for i, name := range args.Mods {
		if name != "" {
			mods[i] = byName[name]
		}
	}
	got := spawnAttrsWithMods(server.ModifierInitData{}, mods)
	want := [4]*server.ModifierEff{
		byName["ArmorQuality1"],
		byName["Material7"],
		byName["Replenishment1"],
		byName["Lightning3"],
	}
	if got.Modifiers != want {
		t.Fatalf("Modifiers = %v, want [quality, material, enchant1, enchant2] = %v", got.Modifiers, want)
	}
}

func TestSpawnModWarningsFor(t *testing.T) {
	const (
		weaponSword = 0x100
		weaponAxe   = 0x1000
		armorShirt  = 0x400
		armorHelm   = 0x400000
	)
	tests := []struct {
		name     string
		itemMask uint32
		armor    bool
		names    [4]string
		mods     [4]*server.ModifierEff
		want     []spawnModWarning
	}{
		{
			name:     "matching weapon mask",
			itemMask: weaponSword,
			names:    [4]string{"SwordQuality"},
			mods:     [4]*server.ModifierEff{{AllowWeapons28: weaponSword}},
		},
		{
			name:     "weapon mask mismatch",
			itemMask: weaponSword,
			names:    [4]string{"AxeQuality"},
			mods:     [4]*server.ModifierEff{{AllowWeapons28: weaponAxe}},
			want: []spawnModWarning{
				{Slot: 0, Name: "AxeQuality", Reason: "not allowed for this weapon"},
			},
		},
		{
			name:     "matching armor mask",
			itemMask: armorShirt,
			armor:    true,
			names:    [4]string{"", "ShirtMaterial"},
			mods:     [4]*server.ModifierEff{nil, {AllowArmor32: armorShirt}},
		},
		{
			name:     "armor mask mismatch",
			itemMask: armorShirt,
			armor:    true,
			names:    [4]string{"", "HelmMaterial"},
			mods:     [4]*server.ModifierEff{nil, {AllowArmor32: armorHelm}},
			want: []spawnModWarning{
				{Slot: 1, Name: "HelmMaterial", Reason: "not allowed for this armor"},
			},
		},
		{
			name:     "zero item mask is not warned",
			itemMask: 0,
			names:    [4]string{"AxeQuality"},
			mods:     [4]*server.ModifierEff{{AllowWeapons28: weaponAxe}},
		},
		{
			name:     "zero allow mask is not warned",
			itemMask: weaponSword,
			names:    [4]string{"Unknown"},
			mods:     [4]*server.ModifierEff{{}},
		},
		{
			name:     "primary enchant position matches",
			itemMask: weaponSword,
			names:    [4]string{"", "", "Fire3"},
			mods:     [4]*server.ModifierEff{nil, nil, {AllowWeapons28: weaponSword, AllowPos36: 1}},
		},
		{
			name:     "primary enchant wrong position",
			itemMask: weaponSword,
			names:    [4]string{"", "", "Fire3"},
			mods:     [4]*server.ModifierEff{nil, nil, {AllowWeapons28: weaponSword, AllowPos36: 2}},
			want: []spawnModWarning{
				{Slot: 2, Name: "Fire3", Reason: "not allowed in this enchantment position"},
			},
		},
		{
			name:     "secondary enchant position matches",
			itemMask: weaponSword,
			names:    [4]string{"", "", "", "Fire3"},
			mods:     [4]*server.ModifierEff{nil, nil, nil, {AllowWeapons28: weaponSword, AllowPos36: 2}},
		},
		{
			name:     "secondary enchant wrong position",
			itemMask: weaponSword,
			names:    [4]string{"", "", "", "Fire3"},
			mods:     [4]*server.ModifierEff{nil, nil, nil, {AllowWeapons28: weaponSword, AllowPos36: 1}},
			want: []spawnModWarning{
				{Slot: 3, Name: "Fire3", Reason: "not allowed in this enchantment position"},
			},
		},
		{
			name:     "zero position mask is not warned",
			itemMask: weaponSword,
			names:    [4]string{"", "", "Fire3"},
			mods:     [4]*server.ModifierEff{nil, nil, {AllowWeapons28: weaponSword}},
		},
		{
			name:     "UserColor is not warned",
			itemMask: weaponSword,
			names:    [4]string{"UserColor5", "usercolor7"},
			mods:     [4]*server.ModifierEff{{AllowWeapons28: weaponAxe}, {AllowArmor32: armorHelm}},
		},
		{
			name:     "UserColor is not warned for armor",
			itemMask: armorShirt,
			armor:    true,
			names:    [4]string{"", "UserColor7"},
			mods:     [4]*server.ModifierEff{nil, {AllowArmor32: armorHelm}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := spawnModWarningsFor(tt.itemMask, tt.armor, tt.names, tt.mods)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("spawnModWarningsFor() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestFinishSpawnedItem(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		finishSpawnedItem(nil)
	})
	t.Run("weapon durability", func(t *testing.T) {
		obj := &server.Object{
			ObjClass:   object.ClassWeapon,
			HealthData: &server.HealthData{Cur: 1, Field2: 1, Max: 100},
		}
		finishSpawnedItem(obj)
		if obj.HealthData.Cur != 100 {
			t.Errorf("Cur = %d, want 100", obj.HealthData.Cur)
		}
		if obj.HealthData.Field2 != 100 {
			t.Errorf("Field2 = %d, want 100", obj.HealthData.Field2)
		}
	})
	t.Run("armor durability", func(t *testing.T) {
		obj := &server.Object{
			ObjClass:   object.ClassArmor,
			HealthData: &server.HealthData{Cur: 1, Max: 50},
		}
		finishSpawnedItem(obj)
		if obj.HealthData.Cur != 50 {
			t.Errorf("Cur = %d, want 50", obj.HealthData.Cur)
		}
	})
	t.Run("wand durability and charges", func(t *testing.T) {
		wand := &server.WandUseData{Charges: 1, MaxCharges: 10, Percent: 42}
		obj := &server.Object{
			ObjClass:    object.ClassWand,
			ObjSubClass: 0x47f0000,
			HealthData:  &server.HealthData{Cur: 1, Max: 20},
		}
		obj.UseData.Ptr = unsafe.Pointer(wand)
		finishSpawnedItem(obj)
		if obj.HealthData.Cur != 20 {
			t.Errorf("Cur = %d, want 20", obj.HealthData.Cur)
		}
		if wand.Charges != 10 {
			t.Errorf("Charges = %d, want 10", wand.Charges)
		}
		if wand.Percent != 42 {
			t.Errorf("Percent = %d, want it unchanged at 42", wand.Percent)
		}
	})
	t.Run("wand without wand use data", func(t *testing.T) {
		obj := &server.Object{ObjClass: object.ClassWand}
		finishSpawnedItem(obj) // must not call UseDataWand
	})
	t.Run("other item", func(t *testing.T) {
		obj := &server.Object{ObjClass: object.ClassFood}
		finishSpawnedItem(obj)
	})
}
