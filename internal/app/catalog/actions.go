package catalog

func (a *Module) LoadSQLCatalog() {
	if a.DB == nil || a.Loaded {
		return
	}
	database, window := a.DB, a.MainWindow
	go func() {
		kws, kwErr := database.GetKeywords()
		fns, fnErr := database.GetFunctions()
		a.DispatchFor(window, func() {
			if kwErr == nil {
				a.Keywords = kws
			}
			if fnErr == nil {
				a.Functions = fns
			}
			a.Loaded = true
		})
	}()
}

func (a *Module) Refresh() {
	if (a.MainWindow == nil && a.DispatchOverride == nil) || a.Loading || a.Busy {
		return
	}
	a.Loading = true
	a.Err = nil
	window, database := a.MainWindow, a.DB
	a.Invalidate()
	go func() {
		items, err := database.GetDatabases()
		a.DispatchFor(window, func() {
			a.Loading = false
			a.Err = err
			if err == nil {
				// Read expansion state when publishing, so toggles made while the
				// request was running are preserved as well.
				previous := make(map[string]Node, len(a.Databases))
				for _, node := range a.Databases {
					previous[node.Label] = node
				}
				a.schemaEpoch++
				a.SchemasByDB = make(map[string][]string)
				a.schemasLoading = make(map[string]bool)
				a.Databases = make([]Node, len(items))
				for i, item := range items {
					old := previous[item.Name]
					// Keep the last loaded tree visible until each branch is replaced
					// by fresh metadata, including during failed refreshes.
					markStale(&old)
					old.Type, old.Label, old.Value, old.HasChild = "database", item.Name, item, true
					a.Databases[i] = old
				}
				if database := a.ActiveDatabase(); database != "" {
					a.EnsureSchemasLoaded(database)
				} else if len(items) > 0 {
					a.EnsureSchemasLoaded(items[0].Name)
				}
			}
		})
	}()
}

func (a *Module) EnsureSchemasLoaded(dbName string) {
	if dbName == "" || a.DB == nil || a.schemasLoading[dbName] {
		return
	}
	if _, ok := a.SchemasByDB[dbName]; ok {
		return
	}
	a.RefreshSchemas(dbName)
}

func (a *Module) RefreshSchemas(dbName string) {
	if dbName == "" || a.DB == nil || a.schemasLoading[dbName] || (a.MainWindow == nil && a.DispatchOverride == nil) {
		return
	}
	if a.schemasLoading == nil {
		a.schemasLoading = make(map[string]bool)
	}
	a.schemasLoading[dbName] = true
	window, database, epoch := a.MainWindow, a.DB, a.schemaEpoch
	go func() {
		items, err := database.GetSchemas(dbName)
		a.DispatchFor(window, func() {
			if epoch != a.schemaEpoch {
				return
			}
			delete(a.schemasLoading, dbName)
			if err != nil {
				return
			}
			names := make([]string, len(items))
			for i, item := range items {
				names[i] = item.Name
			}
			a.SchemasByDB[dbName] = names
		})
	}()
}

// Reject results from branches replaced by a database refresh.
func (a *Module) hasDatabase(node *Node) bool {
	for i := range a.Databases {
		if &a.Databases[i] == node {
			return true
		}
	}
	return false
}

func (a *Module) fetchSchemas(name string, node *Node) {
	if (a.MainWindow == nil && a.DispatchOverride == nil) || node.Loading || (node.Loaded && !node.stale) || node.ErrMsg != "" {
		return
	}
	node.Loading = true
	window, database, epoch := a.MainWindow, a.DB, a.schemaEpoch
	go func() {
		items, err := database.GetSchemas(name)
		a.DispatchFor(window, func() {
			if epoch != a.schemaEpoch || !a.hasDatabase(node) {
				return
			}
			node.Loading = false
			if err != nil {
				node.ErrMsg = err.Error()
				return
			}
			node.Loaded = true
			node.stale = false
			previous := make(map[string]Node, len(node.Children))
			for _, child := range node.Children {
				previous[child.Label] = child
			}
			node.Children = make([]Node, len(items))
			names := make([]string, len(items))
			for i, item := range items {
				names[i] = item.Name
				child := previous[item.Name]
				// Requests for the old schema slice are obsolete after replacement.
				child.Loading = false
				child.Type, child.Label, child.Value, child.HasChild = "schema", item.Name, item, true
				node.Children[i] = child
			}
			a.SchemasByDB[name] = names
		})
	}()
}

func (a *Module) fetchTables(name string, parent, node *Node) {
	if (a.MainWindow == nil && a.DispatchOverride == nil) || node.Loading || (node.Loaded && !node.stale) || node.ErrMsg != "" || parent.Loading || parent.stale {
		return
	}
	node.Loading = true
	window, database, schema, epoch := a.MainWindow, a.DB, node.Label, a.schemaEpoch
	go func() {
		items, err := database.GetTables(name, schema)
		a.DispatchFor(window, func() {
			if epoch != a.schemaEpoch || !a.hasDatabase(parent) || !hasChild(parent, node) {
				return
			}
			node.Loading = false
			if err != nil {
				node.ErrMsg = err.Error()
				return
			}
			node.Loaded = true
			node.stale = false
			node.Children = make([]Node, len(items))
			for i, item := range items {
				node.Children[i] = Node{Type: "table", Label: item.Name, Value: item}
			}
		})
	}()
}

func hasChild(parent, child *Node) bool {
	for i := range parent.Children {
		if &parent.Children[i] == child {
			return true
		}
	}
	return false
}

func markStale(node *Node) {
	node.stale = true
	node.Loading, node.ErrMsg = false, ""
	for i := range node.Children {
		markStale(&node.Children[i])
	}
}

func refreshing(nodes []Node) bool {
	for _, node := range nodes {
		if node.Open && node.ErrMsg == "" && (node.Loading || node.stale || refreshing(node.Children)) {
			return true
		}
	}
	return false
}
