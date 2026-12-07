package catalog

import (
	"duckcat/internal/components/frosted"
	"duckcat/internal/components/liststatus"
	"duckcat/internal/components/lucide"
	"duckcat/internal/db"
	"strings"

	"github.com/egoist/mygo/plugins/loading"
	"github.com/egoist/mygo/ui"
)

// TreeBase supplies keyboard navigation and accessibility. Double-clicking
// a branch toggles it; its arrow supports single clicks after loading.
func (a *Module) databaseTreeItem(c *ui.Context, tree ui.TreeParts, key, label string, node *Node, icon *ui.SVG) ui.TreeItemParts {
	t := c.Theme()
	p := a.CurrentPalette()
	c.Key(key)
	var open *bool
	if node.HasChild {
		open = &node.Open
	}
	item := tree.Item(open)
	item.Row.FillWidth().Height(30).Gap(5).AlignItems(ui.Center).
		Padding(0, 10).PaddingStart(6 + 16*float32(item.Depth())).Radius(t.Radius).Label(label).
		Children(func() {
			ui.Box(c).Size(13, 13).Shrink(0).Children(func() {
				if node.Loading && !node.Loaded {
					loading.Ring(c, loading.Options{Size: 13, Color: t.TextMuted}).Label("Loading")
				} else if open != nil && node.Loaded {
					arrow := lucide.IconChevronRight
					if *open {
						arrow = lucide.IconChevronDown
					}
					ui.Icon(c, arrow).FontSize(13).TextColor(t.TextMuted).
						OnClick(func() { node.Open = !node.Open })
				}
			})
			iconColor := t.TextMuted
			if node.Loaded {
				iconColor = t.Success
			}
			ui.Icon(c, icon).FontSize(13).TextColor(iconColor)
			ui.Text(c, label).FontSize(14).SingleLine().Grow(1).MinWidth(0)
			if node.Type == "database" && node.Value.(db.Database).Readonly {
				ui.Icon(c, lucide.IconLock).FontSize(13).TextColor(t.TextMuted).Tooltip("Readonly")
			}
			if node.Loaded {
				ui.Box(c).Size(6, 6).Shrink(0).Radius(3).Background(t.Success).Tooltip("Loaded")
			}
			if node.ErrMsg != "" {
				ui.Icon(c, lucide.IconWarning).FontSize(13).TextColor(t.TextMuted).Tooltip(node.ErrMsg)
			}
		})
	if open != nil && item.Row.DoubleClicked() {
		*open = !*open
	}
	if item.Row.Hovered() || item.Row.FocusVisible() {
		item.Row.Background(p.Hover)
	}
	return item
}

func (a *Module) View(c *ui.Context) {
	ui.Box(c).Fill().Clip().Label("Database tree").Children(func() {
		ui.Scroll(c).Fill().Gap(0).Padding(4, 8).Children(func() {
			if a.Err != nil || len(a.Databases) == 0 {
				liststatus.View(c, 0, a.Loading, a.Err, !a.Loading, "No databases", a.Refresh)
			}
			tree := ui.TreeBase(c)
			tree.Root.FillWidth().Children(func() {
				for i := range a.Databases {
					node := &a.Databases[i]
					a.databaseNodeView(c, tree, node, node)
				}
			})
		})
		if a.Loading || refreshing(a.Databases) || len(a.schemasLoading) > 0 {
			ui.Progress(c.Key("catalog-refresh-progress"), -1).Absolute().Top(0).Left(0).Right(0).Height(2).Label("Refreshing databases")
		}
	})
}

func (a *Module) databaseNodeView(c *ui.Context, tree ui.TreeParts, root, node *Node) {
	icon := lucide.IconFile
	switch node.Type {
	case "database":
		icon = lucide.IconDatabase
		if node.Value.(db.Database).Path == nil {
			icon = lucide.IconDatabaseMemory
		}
	case "schema":
		icon = lucide.IconFolder
		if node.Open {
			icon = lucide.IconFolderOpen
		}
	}
	// Start guarded loads before building the row so its indicator is current.
	if node.Open {
		if node.Type == "database" {
			a.fetchSchemas(node.Label, node)
		}
		if node.Type == "schema" {
			a.fetchTables(root.Label, root, node)
		}
	}
	item := a.databaseTreeItem(c, tree, node.Label, node.Label, node, icon)
	if node.Type == "database" {
		database := node.Value.(db.Database)
		item.Row.Tooltip(database.Type)
	}
	item.Row.PopoverMenu(func(m *ui.Menu) {
		database := root.Value.(db.Database)
		disabled := a.Busy || a.Loading
		switch node.Type {
		case "database":
			if m.Item("DETACH").Disabled(disabled || strings.EqualFold(database.Name, "duckcat")).Chosen() {
				a.detachDatabase(database.Name)
			}
		case "schema":
			schema := node.Value.(db.Schema)
			if m.Item("DROP Schema…").Danger().Disabled(disabled || database.Readonly || schema.Internal).Chosen() {
				a.DropDialog = dropDialog{Open: true, Target: dropTarget{Kind: "SCHEMA", Database: database.Name, Schema: schema.Name}}
			}
		case "table":
			table := node.Value.(db.Table)
			if m.Item("DROP Table…").Danger().Disabled(disabled || database.Readonly).Chosen() {
				a.DropDialog = dropDialog{Open: true, Target: dropTarget{Kind: "TABLE", Database: database.Name, Schema: table.Schema, Name: table.Name}}
			}
		}
	}, frosted.MenuOptions())
	item.Group(func() {
		if !node.Loaded {
			return
		}
		if node.Loaded && len(node.Children) == 0 {
			label := "No tables"
			if node.Type == "database" {
				label = "No schemas"
			}
			liststatus.View(c, item.Depth()+1, false, nil, true, label, nil)
		}
		for i := range node.Children {
			a.databaseNodeView(c, tree, root, &node.Children[i])
		}
	})
}
