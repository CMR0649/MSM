//go:build linux && !server && gtk3

package main

/*
#cgo pkg-config: gtk+-3.0 webkit2gtk-4.1
#include <gtk/gtk.h>
#include <webkit2/webkit2.h>

static GtkWidget *find_web_view(GtkWidget *widget) {
	if (WEBKIT_IS_WEB_VIEW(widget)) {
		return widget;
	}
	GList *children = gtk_container_get_children(GTK_CONTAINER(widget));
	for (GList *item = children; item != NULL; item = item->next) {
		GtkWidget *found = find_web_view(GTK_WIDGET(item->data));
		if (found != NULL) {
			g_list_free(children);
			return found;
		}
	}
	g_list_free(children);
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
	}()
}
