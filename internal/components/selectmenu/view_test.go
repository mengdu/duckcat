package selectmenu

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSelectMenuUsesCheckmark(t *testing.T) {
	selected := ""
	tt := ui.NewTester(func(c *ui.Context) {
		View(c, "Schema", "main", "schema", []string{"main", "s1"}, func(choice string) {
			selected = choice
		})
	}, 320, 240)
	tt.Frame()

	if err := tt.Click("Schema"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	mainItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "main")
	if !ok {
		t.Fatal("expected main item to have RoleMenuItemCheckBox")
	}
	if !mainItem.Checked {
		t.Fatal("expected selected item main to be checked")
	}

	s1Item, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "s1")
	if !ok {
		t.Fatal("expected s1 item to have RoleMenuItemCheckBox")
	}
	if s1Item.Checked {
		t.Fatal("expected unselected item s1 not to be checked")
	}

	if radio, ok := tt.AccessByRole(ui.RoleMenuItemRadio, ""); ok {
		t.Fatalf("unexpected radio menu item: %+v", radio)
	}

	if err := tt.Click("s1"); err != nil {
		t.Fatal(err)
	}
	if selected != "s1" {
		t.Fatalf("selected = %q, want %q", selected, "s1")
	}
}
