// Package settings holds the notification settings: the defaults every user begins with, and what a caller's own
// settings are made of.
package settings

import "maps"

// defaults are the notification settings every user begins with. They are one map for the process, read wherever a
// user's own settings are not.
var defaults = map[string]any{"email": true, "sms": false, "webhook": false}

// Clone answers the defaults as a document of the caller's own: a copy, so what a caller writes in it touches no other
// user's settings.
func Clone() map[string]any {
	return maps.Clone(defaults)
}
