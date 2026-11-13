//go:build linux && !server && !gtk3

package main

/*
#cgo pkg-config: gtk4 webkitgtk-6.0
#include <gtk/gtk.h>
#include <webkit/webkit.h>

static GtkWidget *find_web_view(GtkWidget *widget) {
	if (WEBKIT_IS_WEB_VIEW(widget)) {
		return widget;
	}
	for (GtkWidget *child = gtk_widget_get_first_child(widget); child != NULL; child = gtk_widget_get_next_sibling(child)) {
		GtkWidget *found = find_web_view(child);
		if (found != NULL) {
			return found;
		}
	}
	return NULL;
}

static gboolean on_context_menu(WebKitWebView *view, WebKitContextMenu *menu, GdkEvent *event, WebKitHitTestResult *hit, gpointer data) {
	return TRUE;
}

static int install_context_menu_blocker(GtkWindow *window) {
	GtkWidget *view = find_web_view(GTK_WIDGET(window));
	if (view == NULL) {
		return 0;
	}
	g_signal_connect(view, "context-menu", G_CALLBACK(on_context_menu), NULL);
	return 1;
}
*/
import "C"

import (
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func disableNativeContextMenu(win *application.WebviewWindow) {
	if win == nil {
		return
	}
	ptr := win.NativeWindow()
	if ptr == nil {
		return
	}
	window := (*C.GtkWindow)(ptr)
	if C.install_context_menu_blocker(window) != 0 {
		return
	}
	// The webview may not be attached during window construction yet.
	go func() {
		for i := 0; i < 20; i++ {
			time.Sleep(50 * time.Millisecond)
			var ok C.int
			application.InvokeSync(func() {
				ok = C.install_context_menu_blocker(window)
			})
			if ok != 0 {
				return
			}
		}
		log.Println("context menu blocker: webview not found")
	}()
}
