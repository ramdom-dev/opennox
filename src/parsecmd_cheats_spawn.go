package opennox

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/brutusmcforce/opennox/legacy"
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
// "spawn <type> [count] [key=value...]" form.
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
		id := noxServer.Modif.Nox_xxx_modifGetIdByName413290(name)
		m := noxServer.Modif.Nox_xxx_modifGetDescById413330(id)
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

func applySpawnMods(obj *server.Object, mods [4]*server.ModifierEff) error {
	if obj == nil {
		return nil
	}
	if !modsRequested(mods) {
		return nil
	}
	if !obj.Class().HasAny(itemClasses) || obj.InitData == nil {
		return fmt.Errorf("item %q does not support modifiers", obj.String())
	}

	// Preserve the item's default modifiers (some special items set defaults
	// in their create callback) and override only the requested slots.
	attrs := spawnAttrsWithMods(*obj.InitDataModifier(), mods)

	// This applies the attributes and sends the change to clients.
	legacy.Nox_xxx_modifSetItemAttrs_4E4990(obj, &attrs)
	return nil
}
