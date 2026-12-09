//go:build darwin

package savedialog

/*
#cgo LDFLAGS: -framework AppKit -framework UniformTypeIdentifiers
#include <stdint.h>
#include <stdlib.h>

void duckcatShowSavePanel(
    uintptr_t handle,
    uintptr_t parentWin,
    const char *title,
    const char *dirPath,
    const char *fileName,
    const char **exts,
    int extCount,
    int createDirs,
    int showHidden
);
*/
import "C"

import (
	"os"
	"path/filepath"
	"runtime/cgo"
	"strings"
	"unsafe"

	"github.com/egoist/mygo"
)

//export duckcatSavePanelComplete
func duckcatSavePanelComplete(handle C.uintptr_t, path *C.char) {
	h := cgo.Handle(handle)
	ch := h.Value().(chan string)
	ch <- C.GoString(path)
	h.Delete()
}

func isExistingDir(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

// Show displays the native save file dialog.
func Show(options mygo.SaveDialogOptions) (string, error) {
	var dirPath, fileName string
	if options.DefaultPath != "" {
		if isExistingDir(options.DefaultPath) {
			dirPath = options.DefaultPath
		} else {
			dirPath = filepath.Dir(options.DefaultPath)
			fileName = filepath.Base(options.DefaultPath)
		}
	}

	var exts []string
	for _, f := range options.Filters {
		for _, ext := range f.Extensions {
			ext = strings.TrimPrefix(strings.TrimSpace(ext), ".")
			if ext == "" || ext == "*" {
				continue
			}
			exts = append(exts, ext)
		}
	}

	var parentHandle uintptr
	if options.Parent != nil {
		parentHandle = options.Parent.NativeHandle()
	}

	done := make(chan string, 1)
	h := cgo.NewHandle(done)

	mygo.RunOnMain(func() {
		cTitle := C.CString(options.Title)
		defer C.free(unsafe.Pointer(cTitle))
		cDir := C.CString(dirPath)
		defer C.free(unsafe.Pointer(cDir))
		cName := C.CString(fileName)
		defer C.free(unsafe.Pointer(cName))

		var cExts **C.char
		if len(exts) > 0 {
			cExtsPtr := C.malloc(C.size_t(len(exts)) * C.size_t(unsafe.Sizeof((*C.char)(nil))))
			defer C.free(cExtsPtr)
			cExtSlice := unsafe.Slice((**C.char)(cExtsPtr), len(exts))
			for i, ext := range exts {
				cs := C.CString(ext)
				defer C.free(unsafe.Pointer(cs))
				cExtSlice[i] = cs
			}
			cExts = (**C.char)(cExtsPtr)
		}

		var createDirs, showHidden C.int
		if options.CreateDirectories {
			createDirs = 1
		}
		if options.ShowHiddenFiles {
			showHidden = 1
		}

		C.duckcatShowSavePanel(
			C.uintptr_t(h),
			C.uintptr_t(parentHandle),
			cTitle,
			cDir,
			cName,
			cExts,
			C.int(len(exts)),
			createDirs,
			showHidden,
		)
	})

	return <-done, nil
}
