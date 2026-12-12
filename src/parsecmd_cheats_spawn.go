package opennox

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/brutusmcforce/opennox/legacy"
	"github.com/brutusmcforce/opennox/libs/object"
	"github.com/brutusmcforce/opennox/server"
)

// spawnArgs is the parsed form of the arguments after "cheat spawn".
type spawnArgs struct {
	Type  string
	Count int
	// Mods holds modifier names by slot, in the same order as
	// server.ModifierInitData: 0 = effectiveness/quality, 1 = material,
	// 2 = enchant1, 3 = enchant2.
	Mods [4]string
}

// parseSpawnArgs parses the arguments that follow the "spawn" console command.
// It accepts the legacy "spawn <type> [count]" form and the extended
// "spawn <type> [count] [quality=NAME] [material=NAME] [enchant1=NAME]
// [enchant2=NAME]" form. "effectiveness" is an alias for "quality". A bare
// integer or count=N sets the count; count defaults to 1.
func parseSpawnArgs(tokens []string) (spawnArgs, error) {
	var args spawnArgs
	args.Count = 1

	if len(tokens) == 0 {
		return args, fmt.Errorf("expected an object name")
	}
	args.Type = tokens[0]

	countSet := false
	slotSet := [4]bool{}

	for _, tok := range tokens[1:] {
		if key, val, ok := strings.Cut(tok, "="); ok {
			key = strings.ToLower(key)
			if val == "" {
				return args, fmt.Errorf("empty value for %q", key)
			}

			switch key {
			case "count":
				if countSet {
					return args, fmt.Errorf("count specified more than once")
				}
				n, err := strconv.Atoi(val)
				if err != nil {
					return args, fmt.Errorf("count must be an integer: %q", val)
				}
				if n < 0 {
					return args, fmt.Errorf("count must not be negative")
				}
				args.Count = n
				countSet = true

			case "quality", "effectiveness":
				if slotSet[0] {
					return args, fmt.Errorf("quality specified more than once")
				}
				args.Mods[0] = val
				slotSet[0] = true

			case "material":
				if slotSet[1] {
					return args, fmt.Errorf("material specified more than once")
				}
				args.Mods[1] = val
				slotSet[1] = true

			case "enchant1":
				if slotSet[2] {
					return args, fmt.Errorf("enchant1 specified more than once")
				}
				args.Mods[2] = val
				slotSet[2] = true

			case "enchant2":
				if slotSet[3] {
					return args, fmt.Errorf("enchant2 specified more than once")
				}
				args.Mods[3] = val
				slotSet[3] = true

			default:
				return args, fmt.Errorf("unknown option %q", key)
			}
			continue
		}

		if countSet {
			return args, fmt.Errorf("unexpected argument %q", tok)
		}
		n, err := strconv.Atoi(tok)
		if err != nil {
			return args, fmt.Errorf("expected a count or key=value, got %q", tok)
		}
		if n < 0 {
			return args, fmt.Errorf("count must not be negative")
		}
		args.Count = n
		countSet = true
	}

	return args, nil
}

// resolveSpawnMods turns the parser's modifier names into live modifier
// descriptors. Unspecified slots stay nil.
func resolveSpawnMods(names [4]string) ([4]*server.ModifierEff, error) {
	var mods [4]*server.ModifierEff
	for i, name := range names {
		if name == "" {
			continue
		}
		m := noxServer.Modif.ByName(name)
		if m == nil {
			return mods, fmt.Errorf("unknown modifier %q", name)
		}
		mods[i] = m
	}
	return mods, nil
}

func modsRequested(mods [4]*server.ModifierEff) bool {
	return mods[0] != nil || mods[1] != nil || mods[2] != nil || mods[3] != nil
}

// spawnModWarning is an advisory warning about a modifier that may not fit the
// item type or slot. The item is still spawned.
type spawnModWarning struct {
	Slot   int
	Name   string
	Reason string
}

// warnItemClasses are the classes for which the spawn warning checks have
// meaningful allow masks. Flags accept modifiers too, but their masks do not
// fit this model.
const warnItemClasses = object.ClassWeapon | object.ClassWand | object.ClassArmor

// Modifier kinds, matching serverModifiers.types.
const (
	modKindEffectiveness = 0 // effectiveness/quality
	modKindMaterial      = 1
	modKindEnchantment   = 2
)

// spawnModWarnings returns advisory warnings for modifiers that probably do
// not fit the item type or slot. It never blocks spawning.
func spawnModWarnings(typ *server.ObjectType, names [4]string, mods [4]*server.ModifierEff) []spawnModWarning {
	if typ == nil {
		return nil
	}
	if !typ.Class().HasAny(warnItemClasses) {
		return nil
	}
	armor := typ.Class().Has(object.ClassArmor)
	var itemMask uint32
	if armor {
		itemMask = noxServer.Armor.Sub_415D10(int(typ.Ind()))
	} else {
		itemMask = noxServer.Weapons.Nox_xxx_ammoCheck_415880(int(typ.Ind()))
	}
	var kinds [4]int
	for i := range kinds {
		kinds[i] = -1
	}
	for i, m := range mods {
		if m != nil {
			kinds[i] = noxServer.Modif.TypeOf(m)
		}
	}
	return spawnModWarningsFor(itemMask, armor, names, kinds, mods)
}

// spawnModWarningsFor is the pure part of spawnModWarnings, so it can be
// tested with representative masks instead of live server state.
func spawnModWarningsFor(itemMask uint32, armor bool, names [4]string, kinds [4]int, mods [4]*server.ModifierEff) []spawnModWarning {
	var out []spawnModWarning
	for slot, m := range mods {
		if m == nil {
			continue
		}
		name := names[slot]
		if name == "" {
			name = m.Name()
		}
		if isUserColorModifier(name) {
			continue
		}
		expected := modKindEffectiveness
		switch {
		case slot == 1:
			expected = modKindMaterial
		case slot >= 2:
			expected = modKindEnchantment
		}
		if kind := kinds[slot]; kind >= 0 && kind != expected {
			out = append(out, spawnModWarning{
				Slot: slot, Name: name, Reason: expectedModKindReason(expected),
			})
		}
		if itemMask != 0 && (m.AllowArmor32 != 0 || m.AllowWeapons28 != 0) {
			if armor {
				if m.AllowArmor32 == 0 {
					out = append(out, spawnModWarning{
						Slot: slot, Name: name, Reason: "only allowed on weapons",
					})
				} else if itemMask&m.AllowArmor32 == 0 {
					out = append(out, spawnModWarning{
						Slot: slot, Name: name, Reason: "not allowed for this armor",
					})
				}
			} else {
				if m.AllowWeapons28 == 0 {
					out = append(out, spawnModWarning{
						Slot: slot, Name: name, Reason: "only allowed on armor",
					})
				} else if itemMask&m.AllowWeapons28 == 0 {
					out = append(out, spawnModWarning{
						Slot: slot, Name: name, Reason: "not allowed for this weapon",
					})
				}
			}
		}
		if slot >= 2 && m.AllowPos36 != 0 && m.AllowPos36&(1<<uint(slot-2)) == 0 {
			out = append(out, spawnModWarning{
				Slot: slot, Name: name, Reason: "not allowed in this enchantment position",
			})
		}
	}
	return out
}

func expectedModKindReason(kind int) string {
	switch kind {
	case modKindEffectiveness:
		return "expected an effectiveness/quality modifier"
	case modKindMaterial:
		return "expected a material modifier"
	case modKindEnchantment:
		return "expected an enchantment modifier"
	default:
		return "wrong modifier type for this slot"
	}
}

func isUserColorModifier(name string) bool {
	const prefix = "UserColor"
	return len(name) >= len(prefix) && strings.EqualFold(name[:len(prefix)], prefix)
}

// spawnAttrsWithMods returns a copy of base with the requested modifier slots
// replaced. Slots use the engine's ModifierInitData order: effectiveness,
// material, primary enchantment, secondary enchantment.
func spawnAttrsWithMods(base server.ModifierInitData, mods [4]*server.ModifierEff) server.ModifierInitData {
	for i, m := range mods {
		if m != nil {
			base.Modifiers[i] = m
		}
	}
	return base
}

// applySpawnMods assumes obj is a non-nil item with modifiers requested and an
// item class that supports modifiers. It still guards against missing InitData,
// which would make the modifier write invalid.
func applySpawnMods(obj *server.Object, mods [4]*server.ModifierEff) error {
	if obj.InitData == nil {
		return fmt.Errorf("item %q does not support modifiers", obj.String())
	}

	// Preserve the item's default modifiers (some special items set defaults
	// in their create callback) and override only the requested slots.
	attrs := spawnAttrsWithMods(*obj.InitDataModifier(), mods)

	// This applies the attributes and sends the change to clients.
	legacy.Nox_xxx_modifSetItemAttrs_4E4990(obj, &attrs)
	return nil
}
