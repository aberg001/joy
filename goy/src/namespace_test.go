package main

import "testing"

func TestEveryPrimitiveHasAHome(t *testing.T) {
	initOptableFull()
	seen := map[string]bool{}
	for _, op := range optable {
		if op.name == "" {
			break
		}
		if seen[op.name] {
			continue
		}
		seen[op.name] = true
		if internalPrimitive(op.name) || coreGlobals[op.name] {
			if primModule[op.name] != "" {
				t.Errorf("%s is both core/internal and module %s", op.name, primModule[op.name])
			}
			continue
		}
		if primModule[op.name] == "" {
			t.Errorf("%s has no core or module home", op.name)
		}
	}
}

func TestSlimSymbolTable(t *testing.T) {
	ec := newEC()
	initSymbolTable(ec)
	if ec.Globals["sqrt"] != nil {
		t.Fatal("sqrt should not be global at slim startup")
	}
	if primitiveEntry(ec, "sqrt") == nil || primitiveEntry(ec, "sqrt").Proc == nil {
		t.Fatal("math.sqrt should be registered")
	}
	if ec.Globals["+"] == nil || ec.Globals["+"].Proc == nil {
		t.Fatal("+ should stay global")
	}
	if ec.Globals["math"] == nil || !ec.Globals["math"].IsModule {
		t.Fatal("math module missing")
	}
	if primitiveEntry(ec, "linrec") == nil {
		t.Fatal("comb.linrec should be registered")
	}
	if ec.Globals["setopt"] != nil {
		t.Fatal("setopt should not be global at slim startup")
	}
	if primitiveEntry(ec, "setopt") == nil || primitiveEntry(ec, "setopt").Proc == nil {
		t.Fatal("sys.setopt should be registered")
	}
	if primitiveEntry(ec, "help") == nil || primitiveEntry(ec, "help").Proc == nil {
		t.Fatal("sys.help should be registered")
	}
	if ec.Globals["sys"] == nil || !ec.Globals["sys"].IsModule {
		t.Fatal("sys module missing")
	}
	if ec.Globals["joy"] != nil || ec.Globals["meta"] != nil {
		t.Fatal("joy and meta modules should be gone")
	}
}

func TestJoy1AliasKeepsPrimitive(t *testing.T) {
	ec := newEC()
	initOptableFull()
	initSymbolTable(ec)
	field := primitiveEntry(ec, "sqrt")
	alias := &Entry{Name: "sqrt", Alias: field}
	ec.Globals["sqrt"] = alias
	if resolveEntry(alias).Proc == nil {
		t.Fatal("alias should resolve to math.sqrt")
	}
	if resolveEntry(alias) != field {
		t.Fatal("alias should point at the module field")
	}
}
