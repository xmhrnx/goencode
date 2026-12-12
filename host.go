package main

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/notification"
	"github.com/xmhrnx/giode/v2/system/power"
)

// storeHost gives the store the app's notifications and keep-alive, which
// Giode keeps in their own packages.
type storeHost struct{ *giode.App }

func (h storeHost) Notify(title, body string) error {
	return notification.Notify(h.App, title, body)
}

func (h storeHost) KeepAlive(reason string) (func(), error) {
	return power.KeepAlive(h.App, reason)
}
