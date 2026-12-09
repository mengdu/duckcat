#import <AppKit/AppKit.h>
#import <UniformTypeIdentifiers/UniformTypeIdentifiers.h>
#include <stdint.h>
#include "_cgo_export.h"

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
) {
    @autoreleasepool {
        [[NSUserDefaults standardUserDefaults] setBool:NO forKey:@"NSNavLastUserSetHideExtensionButtonState"];

        NSSavePanel *panel = [NSSavePanel savePanel];
        if (title != NULL && title[0] != '\0') {
            panel.title = [NSString stringWithUTF8String:title];
        }
        panel.canCreateDirectories = createDirs != 0;
        panel.showsHiddenFiles = showHidden != 0;
        panel.canSelectHiddenExtension = YES;
        panel.allowsOtherFileTypes = YES;
        panel.extensionHidden = NO;

        if (dirPath != NULL && dirPath[0] != '\0') {
            NSString *dirStr = [NSString stringWithUTF8String:dirPath];
            if (dirStr != nil) {
                panel.directoryURL = [NSURL fileURLWithPath:dirStr isDirectory:YES];
            }
        }

        if (exts != NULL && extCount > 0) {
            NSMutableArray<UTType *> *types = [NSMutableArray arrayWithCapacity:(NSUInteger)extCount];
            for (int i = 0; i < extCount; i++) {
                if (exts[i] == NULL || exts[i][0] == '\0') {
                    continue;
                }
                NSString *extStr = [NSString stringWithUTF8String:exts[i]];
                if (extStr != nil) {
                    UTType *ut = [UTType typeWithFilenameExtension:extStr];
                    if (ut != nil) {
                        [types addObject:ut];
                    }
                }
            }
            if (types.count > 0) {
                panel.allowedContentTypes = types;
            }
        }

        if (fileName != NULL && fileName[0] != '\0') {
            NSString *nameStr = [NSString stringWithUTF8String:fileName];
            if (nameStr != nil) {
                panel.nameFieldStringValue = nameStr;
            }
        }
        panel.extensionHidden = NO;

        NSWindow *parent = (NSWindow *)parentWin;
        if (parent != nil && [parent isVisible]) {
            [panel retain];
            [panel beginSheetModalForWindow:parent completionHandler:^(NSModalResponse resp) {
                @autoreleasepool {
                    if (resp == NSModalResponseOK && panel.URL != nil) {
                        const char *p = panel.URL.path.UTF8String;
                        duckcatSavePanelComplete(handle, (char *)(p != NULL ? p : ""));
                    } else {
                        duckcatSavePanelComplete(handle, (char *)"");
                    }
                    [panel release];
                }
            }];
            return;
        }

        [[NSApplication sharedApplication] activateIgnoringOtherApps:YES];
        NSModalResponse resp = [panel runModal];
        if (resp == NSModalResponseOK && panel.URL != nil) {
            const char *p = panel.URL.path.UTF8String;
            duckcatSavePanelComplete(handle, (char *)(p != NULL ? p : ""));
        } else {
            duckcatSavePanelComplete(handle, (char *)"");
        }
    }
}
