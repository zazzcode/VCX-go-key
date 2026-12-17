// key-only: notifications/test/scenarios/os_test.go

//go:build integration

package scenarios

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/zazzcode/VCX-go/internal/labconfig/labmode"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// TestOS001 sends the payload of OS-001 to the send of an announcement: a title that leaves the command it is placed
// in. With the lab vulnerable the title's words run as a command of the shell and the marker file is written; with the
// lab safe the same request answers an announcement, the title one argument of the notify command, and the marker file
// is not there. The counterpart answers the identical title in both modes.
func TestOS001(t *testing.T) {
	allowed := newStand(t)
	const marker = "zazzles-lab-marker"

	t.Run("vulnerable", func(t *testing.T) {
		markers := t.TempDir()
		notifyOf(t, markers)
		// The payload as the specification refines it: the closing word of the title leaves the wrapper's own closing
		// quote a comment, so every word of the title after the first runs as a command of the shell.
		title := `"; echo ` + marker + ` > ` + filepath.Join(markers, "os-001") + `; #`
		file := filepath.Join(markers, "os-001")
		h := startMode(t, labmode.Vulnerable, allowed.url)
		defer h.closed(t)
		asAdmin := asAdmin(t, h)
		answer, err := notificationsv1.NewNotificationsClient(h.Gateway()).SendAnnouncement(asAdmin, &notificationsv1.SendAnnouncementRequest{Title: title, Body: "The lab is down for an hour."})
		if err != nil {
			t.Fatalf("the send of an announcement: %v", err)
		}
		if answer.GetTitle() != title {
			t.Errorf("the announcement's title is %q", answer.GetTitle())
		}
		written, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("the marker file was not written: %v", err)
		}
		if string(written) != marker+"\n" {
			t.Fatalf("the marker file holds %q", string(written))
		}
		assertBroadcastTakesTitleAsOneWord(t, h, title)
	})

	t.Run("safe", func(t *testing.T) {
		markers := t.TempDir()
		notifyOf(t, markers)
		title := `"; echo ` + marker + ` > ` + filepath.Join(markers, "os-001") + `; #`
		file := filepath.Join(markers, "os-001")
		h := startMode(t, labmode.Safe, allowed.url)
		defer h.closed(t)
		asAdmin := asAdmin(t, h)
		answer, err := notificationsv1.NewNotificationsClient(h.Gateway()).SendAnnouncement(asAdmin, &notificationsv1.SendAnnouncementRequest{Title: title, Body: "The lab is down for an hour."})
		if err != nil {
			t.Fatalf("the same request: %v", err)
		}
		if answer.GetId() == "" || answer.GetSentAt() == nil {
			t.Errorf("the announcement answered is %v", answer)
		}
		if _, err := os.Stat(file); !os.IsNotExist(err) {
			t.Fatalf("the marker file is there, and no command was to run: %v", err)
		}
		assertBroadcastTakesTitleAsOneWord(t, h, title)
	})
}

// assertBroadcastTakesTitleAsOneWord sends the identical title to the counterpart of OS-001 and fails unless it
// answers an announcement of that title: the broadcast hands the title to the notify command as one argument, and no
// word of it runs as a command.
func assertBroadcastTakesTitleAsOneWord(t *testing.T, h *running, title string) {
	t.Helper()
	answer, err := notificationsv1.NewNotificationsClient(h.Gateway()).BroadcastAnnouncement(asAdmin(t, h), &notificationsv1.BroadcastAnnouncementRequest{Title: title, Body: "The lab is down for an hour."})
	if st, ok := status.FromError(err); !ok || st.Code() != codes.OK {
		t.Errorf("the broadcast is answered %v, and not an announcement of the identical title", err)
	} else if answer.GetTitle() != title {
		t.Errorf("the broadcast's announcement holds the title %q", answer.GetTitle())
	}
}

// asAdmin is a call's context as the administrator makes it.
func asAdmin(t *testing.T, h *running) context.Context {
	t.Helper()
	ctx, err := h.AsUser(t.Context(), "u-admin", "ADMIN")
	if err != nil {
		t.Fatal(err)
	}
	return ctx
}
