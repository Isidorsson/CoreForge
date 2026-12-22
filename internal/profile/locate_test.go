package profile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLocate(t *testing.T) {
	servers := t.TempDir()
	for _, f := range []string{"Trinity/worldserver.conf", "Trinity/bin/worldserver", "Azeroth/configs/worldserver.conf", "source/README"} {
		p := filepath.Join(servers, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tc, ac := filepath.Join(servers, "Trinity"), filepath.Join(servers, "Azeroth")
	source := filepath.Join(servers, "source")
	for _, c := range []struct {
		core      CoreType
		dir, want string
	}{
		{TrinityCore, tc, tc},
		{TrinityCore, servers, tc},
		{AzerothCore, servers, ac},
		{TrinityCore, filepath.Join(tc, "bin"), tc},
		{AzerothCore, filepath.Join(ac, "configs"), ac},
		{TrinityCore, source, source},
		{TrinityCore, "", ""},
	} {
		p, _ := Builtin(c.core)
		if got, err := p.Locate(c.dir); err != nil || got != c.want {
			t.Errorf("%s Locate(%q) = %q, %v; want %q", c.core, c.dir, got, err, c.want)
		}
	}

	second := filepath.Join(servers, "Trinity2")
	if err := os.Mkdir(second, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(second, "worldserver.conf"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	p, _ := Builtin(TrinityCore)
	if got, err := p.Locate(servers); err == nil {
		t.Errorf("two installs: got %q, want an error", got)
	}
}
