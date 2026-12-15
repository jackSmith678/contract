//go:build cgo

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

static NSMenu *menuGroup(NSMenu *bar, NSString *title) {
 NSMenuItem *item = [bar addItemWithTitle:title action:NULL keyEquivalent:@""];
 NSMenu *menu = [[NSMenu alloc] initWithTitle:title];
 [item setSubmenu:menu];
 return menu;
}

static void setupDesktopMenu(void) {
 @autoreleasepool {
  NSMenu *bar = [[NSMenu alloc] initWithTitle:@""];
  NSMenu *app = menuGroup(bar,@"contractG");
  [app addItemWithTitle:@"关于 contractG" action:@selector(orderFrontStandardAboutPanel:) keyEquivalent:@""];
  [app addItemWithTitle:@"隐藏 contractG" action:@selector(hide:) keyEquivalent:@"h"];
  [app addItemWithTitle:@"退出 contractG" action:@selector(terminate:) keyEquivalent:@"q"];
  NSMenu *edit = menuGroup(bar,@"编辑");
  [edit addItemWithTitle:@"撤销" action:@selector(undo:) keyEquivalent:@"z"];
  [edit addItemWithTitle:@"重做" action:@selector(redo:) keyEquivalent:@"Z"];
  [edit addItem:[NSMenuItem separatorItem]];
  [edit addItemWithTitle:@"剪切" action:@selector(cut:) keyEquivalent:@"x"];
  [edit addItemWithTitle:@"复制" action:@selector(copy:) keyEquivalent:@"c"];
  [edit addItemWithTitle:@"粘贴" action:@selector(paste:) keyEquivalent:@"v"];
  [edit addItemWithTitle:@"全选" action:@selector(selectAll:) keyEquivalent:@"a"];
  NSMenu *window = menuGroup(bar,@"窗口");
  [window addItemWithTitle:@"最小化" action:@selector(performMiniaturize:) keyEquivalent:@"m"];
  [window addItemWithTitle:@"关闭" action:@selector(performClose:) keyEquivalent:@"w"];
  [NSApp setMainMenu:bar];
 }
}
*/
import "C"

func init() { desktopMenu = func() { C.setupDesktopMenu() } }
