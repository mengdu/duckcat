//go:build !darwin

package savedialog

import "github.com/egoist/mygo"

// Show displays the native save file dialog.
func Show(options mygo.SaveDialogOptions) (string, error) {
	return mygo.Dialog.Save(options)
}
